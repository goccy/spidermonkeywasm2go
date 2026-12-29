//go:build !arm64 && !amd64

package p48

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p47"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn191(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 != 0 {
		m.StepsLeft = a - 1
		Fn193(m, l0, l1)
		a = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.StepsLeft = a - 1
		Fn197(m, 25335952, 35, 21517600)
		a = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn195(m *base.Module) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, b, g, p, h, f, i, q, c, e, j, k, r, s, l, t int32
	var u, v, n, w, x int32
	var y int64
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25335952
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21517600
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	p = m.G0
	h = 16
	f = p - h
	m.G0 = f
	i = b + 20
	y = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = y
	q = m.G0
	c = q - h
	m.G0 = c
	e = f + 4
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k&g != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(k) >> 1)
		*(*int32)(unsafe.Add(a, uint32(c))) = r
		s = *(*int32)(unsafe.Add(a, uint32(e)+4))
		l = *(*int32)(unsafe.Add(a, uint32(e)+8))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
		m.StepsLeft = d - 1
		Fn535(m, c, 25335236, s, t, u)
		a = m.M
		d = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		v = *(*int32)(unsafe.Add(a, uint32(e)+4))
		n = *(*int32)(unsafe.Add(a, uint32(e)+8))
		w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
		m.StepsLeft = d - 1
		Fn535(m, c, 25335264, v, w, x)
		a = m.M
		d = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, b, g, p, h, f, i, q, c, e, j, k, r, s, l, t int32
	var u, v, n, w, x int32
	var y int64
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	p = m.G0
	h = 16
	f = p - h
	m.G0 = f
	i = b + 20
	y = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = y
	q = m.G0
	c = q - h
	m.G0 = c
	e = f + 4
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k&g != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(k) >> 1)
		*(*int32)(unsafe.Add(a, uint32(c))) = r
		s = *(*int32)(unsafe.Add(a, uint32(e)+4))
		l = *(*int32)(unsafe.Add(a, uint32(e)+8))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
		m.StepsLeft = d - 1
		Fn535(m, c, 25335236, s, t, u)
		a = m.M
		d = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		v = *(*int32)(unsafe.Add(a, uint32(e)+4))
		n = *(*int32)(unsafe.Add(a, uint32(e)+8))
		w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
		m.StepsLeft = d - 1
		Fn535(m, c, 25335264, v, w, x)
		a = m.M
		d = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, b, t, q, T, d, u, U, n, v, V, g, j, w, x, W int32
	var X, y, Y, Z, aa, z, ab, ac, A, r, ad, e, B, ae, o, C int32
	var af, h, k, D, E, ag, ah, F, ai, aj, ak, G, al, am, H, s int32
	var an, f, I, ao, p, J, ap, i, l, K, L, aq, ar, N, as, at int32
	var au, O, av, aw int32
	var P, ax, Q, ay, R, az int64
	S = m.G0
	b = S - 32
	m.G0 = b
	if uint32(l0) <= uint32(l2) {
		if base.B2i32(uint32(l0) <= uint32(l1))|base.B2i32(uint32(l2) < uint32(l1)) != 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
			H = 12
			R = 154618822656
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(b+H) | R
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(b+8) | R
			s = 16
			an = m.G0
			f = an - 32
			m.G0 = f
			*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + s
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = 8389257
			I = 1
			*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(I)
			*(*int32)(unsafe.Add(a, uint32(f)+24)) = l3
			*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + H
			ao = m.G0
			p = ao - s
			m.G0 = p
			J = f + 20
			az = *(*int64)(unsafe.Add(a, uint32(J)))
			*(*int32)(unsafe.Add(a, uint32(p)+12)) = J
			*(*int64)(unsafe.Add(a, uint32(p)+4)) = az
			ap = m.G0
			i = ap - s
			m.G0 = i
			l = p + 4
			K = *(*int32)(unsafe.Add(a, uint32(l)))
			L = *(*int32)(unsafe.Add(a, uint32(K)+4))
			if L&I != 0 {
				aq = *(*int32)(unsafe.Add(a, uint32(K)))
				*(*int32)(unsafe.Add(a, uint32(i)+4)) = int32(uint32(L) >> 1)
				*(*int32)(unsafe.Add(a, uint32(i))) = aq
				ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
				N = *(*int32)(unsafe.Add(a, uint32(l)+8))
				as = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
				at = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
				m.StepsLeft = c - 1
				Fn535(m, i, 25335236, ar, as, at)
				a = m.M
				c = m.StepsLeft
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(i))) = -2147483648
				*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
				au = *(*int32)(unsafe.Add(a, uint32(l)+4))
				O = *(*int32)(unsafe.Add(a, uint32(l)+8))
				av = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
				aw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
				m.StepsLeft = c - 1
				Fn535(m, i, 25335264, au, av, aw)
				a = m.M
				c = m.StepsLeft
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
			t = 12
			P = 154618822656
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(b+t) | P
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(b+8) | P
			q = 16
			T = m.G0
			d = T - 32
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + q
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8389105
			u = 1
			*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(u)
			*(*int32)(unsafe.Add(a, uint32(d)+24)) = l3
			*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + t
			U = m.G0
			n = U - q
			m.G0 = n
			v = d + 20
			ax = *(*int64)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
			*(*int64)(unsafe.Add(a, uint32(n)+4)) = ax
			V = m.G0
			g = V - q
			m.G0 = g
			j = n + 4
			w = *(*int32)(unsafe.Add(a, uint32(j)))
			x = *(*int32)(unsafe.Add(a, uint32(w)+4))
			if x&u != 0 {
				W = *(*int32)(unsafe.Add(a, uint32(w)))
				*(*int32)(unsafe.Add(a, uint32(g)+4)) = int32(uint32(x) >> 1)
				*(*int32)(unsafe.Add(a, uint32(g))) = W
				X = *(*int32)(unsafe.Add(a, uint32(j)+4))
				y = *(*int32)(unsafe.Add(a, uint32(j)+8))
				Y = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
				Z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
				m.StepsLeft = c - 1
				Fn535(m, g, 25335236, X, Y, Z)
				a = m.M
				c = m.StepsLeft
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(g))) = -2147483648
				*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
				aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
				z = *(*int32)(unsafe.Add(a, uint32(j)+8))
				ab = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
				ac = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
				m.StepsLeft = c - 1
				Fn535(m, g, 25335264, aa, ab, ac)
				a = m.M
				c = m.StepsLeft
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		A = 12
		Q = 154618822656
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(b+A) | Q
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(b+8) | Q
		r = 16
		ad = m.G0
		e = ad - 32
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + r
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = 8389200
		B = 1
		*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(B)
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = l3
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + A
		ae = m.G0
		o = ae - r
		m.G0 = o
		C = e + 20
		ay = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
		*(*int64)(unsafe.Add(a, uint32(o)+4)) = ay
		af = m.G0
		h = af - r
		m.G0 = h
		k = o + 4
		D = *(*int32)(unsafe.Add(a, uint32(k)))
		E = *(*int32)(unsafe.Add(a, uint32(D)+4))
		if E&B != 0 {
			ag = *(*int32)(unsafe.Add(a, uint32(D)))
			*(*int32)(unsafe.Add(a, uint32(h)+4)) = int32(uint32(E) >> 1)
			*(*int32)(unsafe.Add(a, uint32(h))) = ag
			ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
			F = *(*int32)(unsafe.Add(a, uint32(k)+8))
			ai = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
			aj = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
			m.StepsLeft = c - 1
			Fn535(m, h, 25335236, ah, ai, aj)
			a = m.M
			c = m.StepsLeft
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(h))) = -2147483648
			*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
			ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
			G = *(*int32)(unsafe.Add(a, uint32(k)+8))
			al = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
			am = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
			m.StepsLeft = c - 1
			Fn535(m, h, 25335264, ak, al, am)
			a = m.M
			c = m.StepsLeft
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func Fn301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, o, b, p, h, g, i, q, c, e, j, k, r, s, l, t int32
	var u, v, n, w, x int32
	var y int64
	f = 1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1<<(uint(f)%32) | f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	p = m.G0
	h = 16
	g = p - h
	m.G0 = g
	i = b + 20
	y = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = y
	q = m.G0
	c = q - h
	m.G0 = c
	e = g + 4
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k&f != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(k) >> 1)
		*(*int32)(unsafe.Add(a, uint32(c))) = r
		s = *(*int32)(unsafe.Add(a, uint32(e)+4))
		l = *(*int32)(unsafe.Add(a, uint32(e)+8))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
		m.StepsLeft = d - 1
		Fn535(m, c, 25335236, s, t, u)
		a = m.M
		d = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		v = *(*int32)(unsafe.Add(a, uint32(e)+4))
		n = *(*int32)(unsafe.Add(a, uint32(e)+8))
		w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
		m.StepsLeft = d - 1
		Fn535(m, c, 25335264, v, w, x)
		a = m.M
		d = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn518(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, i, d, e, j, k, l, b, f, n, g, o, p, q, h, r int32
	var s, t int32
	_, _, _, _ = k, l, p, t
	if l1&1073741823 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn197(m, 25335376, 73, 25335412)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
d:
	if l1 != -2147483648 {
		b = l1
		goto b
	}
	c = -2147483648
	i = 0
	d = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(m.M, uint32(l0))), base.Ui32(c), base.Ui32(i)))
	if d != c {
		b = d
		goto b
	}
	e = 1
	j = 4
	k = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(m.M, uint32(l0)+4)), base.Ui32(e)))
	l = base.AtomicNotify(m, l0, j, e)
	goto a
b:
	if b != 1073741824 {
		goto e
	}
c:
	h = 1073741824
	r = 0
	s = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(m.M, uint32(l0))), base.Ui32(h), base.Ui32(r)))
	if s != h {
		goto a
	}
	t = base.AtomicNotify(m, l0, int32(0), int32(2147483647))
	m.StepsLeft = a
	return
e:
	if b != -1073741824 {
		goto a
	}
	f = -1073741824
	n = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(m.M, uint32(l0))), base.Ui32(f), base.Ui32(int32(1073741824))))
	if n != f {
		goto a
	}
	g = 1
	o = 4
	p = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(m.M, uint32(l0)+4)), base.Ui32(g)))
	q = base.AtomicNotify(m, l0, o, g)
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var f uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, bL, bM, c, bN, s, bO, ak, bP, A, bQ, bR, H, al, x int32
	var B, h, am, an, ao, ap, aq, i, ar, as, at, I, au, av, aw, ax int32
	var C, bS, bT, J, K, L, N, O, P, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, Q, ay, az, b4, b5, b6, b7, b8, b9, ca, cb, cc, y int32
	var aA, cd, ce, R, aB, aC, aD, aE, aF, cf, cg, aG, aH, ch, ci, S int32
	var T, aI, aJ, aK, U, cj, ck, cl, V, aL, W, cm, aM, aN, aO, cn int32
	var aP, co, l, aQ, cp, aR, D, aS, cq, o, t, aT, aU, cr, cs, aV int32
	var ct, cu, cv, aW, cw, cx, X, aX, aY, aZ, cy, cz, n, a0, cA, a1 int32
	var E, a2, cB, p, u, a3, a4, cC, cD, a5, cE, cF, cG, a6, cH, cI int32
	var cJ, Y, a7, a8, a9, cK, cL, Z, ba, bb, bc, cM, q, bd, be, bf int32
	var cN, e, bg, cO, k, cP, g, F, cQ, r, aa, cR, bh, cS, j, ab int32
	var bi, cT, bj, ac, bk, cU, ad, cV, d, cW, ae, bl, bm, bn, cX, cY int32
	var cZ, bo, v, c0, c1, c2, c3, bp, w, c4, c5, bq, c6, c7, c8, c9 int32
	var da, db, br, dc, G, af, bs, dd, bt, bu, de, df, dg, ag, bv, dh int32
	var bw, di, dj, dk, bx, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, by, dw, z, ah, bz, bA, bB, bC, bD, bE, bF int64
	var dx, dy, bG, bH, dz, bI, bJ, bK int64
	_, _, _, _, _, _, _ = bT, cl, db, df, dg, dj, dn
	ai = l3
	aj = l4
	bL = 0
	bM = m.G0
	c = bM - 640
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	bN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[0])), base.Ui32(int32(1))))
	if bL <= bN {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(c+24) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(c+32) | 292057776128
	m.StepsLeft = b - 1
	Fn538(m, c+592, c+639, 8637567, c - -64)
	a = m.M
	b = m.StepsLeft
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+596))
	m.StepsLeft = b - 1
	Fn539(m, b6, b7)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	br = 1
	dc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, _consts[1])), base.Ui32(br)))
	G = dc - br
	if G&-1073741825 == -2147483648 {
		goto u
	}
v:
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(do)
	if ai != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn538(m, c - -64, c+639, 25335454, 91)
	a = m.M
	b = m.StepsLeft
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn539(m, dp, dq)
	a = m.M
	b = m.StepsLeft
	goto g
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	m.StepsLeft = b - 1
	m.T0[ca].(func(*base.Module, int32, int32))(m, c+8, b8)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj != 0 {
		R = 3
		goto h
	}
	aA = 1
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aA) < uint32(cd) {
		R = aA
		goto h
	}
	m.StepsLeft = b - 1
	ce = Fn540(m)
	a = m.M
	b = m.StepsLeft
	R = ce & 255
h:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cb
	aB = 12
	aC = c - -64
	aD = *(*int32)(unsafe.Add(a, uint32(cc+aB)))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32, int32))(m, aC, y)
	a = m.M
	b = m.StepsLeft
	ds = *(*int64)(unsafe.Add(a, uint32(c)+64))
	dt = *(*int64)(unsafe.Add(a, uint32(c)+72))
	if base.B2i32(ds^7199936582794304877|(dt^-5076933981314334344) == 0) == 0 {
		goto x
	}
	aE = y
	aF = 4
y:
	cf = *(*int32)(unsafe.Add(a, uint32(y+aF)))
	cg = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = cf
	aH = cg
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aH
	ch = 0
	ci = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(ch), base.Ui32(int32(1))))
	if ci != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25335104
	cm = m.G1
	aM = cm + 8
	by = *(*int64)(unsafe.Add(a, uint32(aM)))
	if by == 0 {
		goto C
	}
	bA = by
D:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bA
	aN = c - -64
	aO = 512
	base.MemoryFill(m, aN, int32(0), aO)
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = aN
	bB = 163208757248
	bC = base.I64_extend_i32_u(c+40) | bB
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = bC
	bD = base.I64_extend_i32_u(c+36) | 292057776128
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = bD
	bE = base.I64_extend_i32_u(c+56) | 296352743424
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = bE
	bF = base.I64_extend_i32_u(c+48) | bB
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = c + 576
	m.StepsLeft = b - 1
	cn = Fn201(m, c+624, 25334924, 8637528, c+592)
	a = m.M
	b = m.StepsLeft
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+624)))
	if cn != 0 {
		goto E
	}
	if aP != 3 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+628))
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	aY = *(*int32)(unsafe.Add(a, uint32(X+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ != 0 {
		goto F
	}
G:
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if cy != 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)+584))
	if 513 <= uint32(q) {
		goto J
	}
	bg = c + 592
	cO = m.G0
	k = cO - 16
	m.G0 = k
	if q != 0 {
		goto K
	}
L:
	cU = 4
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(cU)
M:
	m.G0 = k + 16
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	if cW != 3 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+596))
	bl = *(*int32)(unsafe.Add(a, uint32(ae)))
	bm = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn != 0 {
		goto N
	}
O:
	cX = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if cX != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
e:
	switch R - 1 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto b
	default:
	}
	cY = 0
	cZ = m.G0
	bo = 16
	v = cZ - bo
	m.G0 = v
	*(*uint8)(unsafe.Add(a, uint32(v)+7)) = uint8(cY)
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(v+7) | 300647710720
	m.StepsLeft = b - 1
	Fn538(m, c - -64, c+639, 8389316, v+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + bo
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn539(m, c0, c1)
	a = m.M
	b = m.StepsLeft
b:
	c9 = 0
	da = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(c9)))
	if da != 2 {
		goto d
	}
	db = base.AtomicNotify(m, int32(0), int32(25945316), int32(1))
	goto d
s:
	s = m.G1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bO == 0 {
		goto T
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	m.T0[b2].(func(*base.Module, int32, int32))(m, c, l0)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != 0 {
		goto U
	}
	ay = 0
V:
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = ay
	if Q != 0 {
		goto W
	}
	az = 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(c+576) | 163208757248
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(c+32) | 292057776128
	m.StepsLeft = b - 1
	Fn538(m, c+592, c+639, 8635120, c - -64)
	a = m.M
	b = m.StepsLeft
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+596))
	m.StepsLeft = b - 1
	Fn539(m, b4, b5)
	a = m.M
	b = m.StepsLeft
	goto g
T:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(ak)
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bP + ak
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[1]))))
	if uint32(A) <= 1073741821 {
		goto Y
	}
Z:
	bR = 25945276
	H = -100
aa:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[1]))))
	if al == 1073741823 {
		goto ab
	}
ac:
	x = al
	B = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B&1 == 0 {
		goto ad
	}
	i = x
ae:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1073741824
	as = i & ar
	at = 0
	I = i & 1073741823
	au = 1073741821
	if base.B2i32(as == at)&base.B2i32(uint32(I-1) < uint32(au))|base.B2i32(uint32(i) < uint32(ar))&base.B2i32(uint32(I) <= uint32(au)) == at {
		goto af
	}
	aw = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[1])), base.Ui32(i), base.Ui32(i+1)))
	if aw == i {
		goto j
	}
	ax = aw
ag:
	i = ax
	goto ae
k:
	bU = *(*int32)(unsafe.Add(a, _consts[2]))
	if bU == 0 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	m.StepsLeft = b - 1
	m.T0[bX].(func(*base.Module, int32, int32))(m, c+16, bV)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+77)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(ai)
	dr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dr
	bY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bY
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
	b0 = *(*int32)(unsafe.Add(a, _consts[4]))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	m.StepsLeft = b - 1
	m.T0[b1].(func(*base.Module, int32, int32))(m, bZ, c - -64)
	a = m.M
	b = m.StepsLeft
	goto d
Y:
	bQ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[1])), base.Ui32(A), base.Ui32(A+1)))
	if bQ == A {
		goto k
	}
	goto Z
ab:
	if H != 0 {
		H = H + 1
		goto aa
	}
	goto ac
j:
	goto k
c:
	bS = 0
	bT = base.AtomicWait32(m, bR, bS, C|1073741824, int64(-1))
	J = 1
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[1]))))
	if K&2147483647 != 1073741823 {
		x = K
		B = J
		goto f
	}
	L = K
	N = -100
ah:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 0
	if base.B2i32(N == O)|base.B2i32(L < O) == O {
		goto ai
	}
	x = L
	B = J
	goto f
l:
	m.StepsLeft = b - 1
	Fn197(m, 25335324, 73, 25335360)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	h = x
aj:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1073741823
	an = h & am
	if base.B2i32(1073741821 < uint32(an))|base.B2i32(uint32(am) < uint32(h)) == 0 {
		goto ak
	}
	if an == 1073741822 {
		goto l
	}
	if h&1073741824 != 0 {
		C = h
		goto c
	}
	ap = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[1])), base.Ui32(h), base.Ui32(h|1073741824)))
	if ap == h {
		C = h
		goto c
	}
	aq = ap
al:
	h = aq
	goto aj
ak:
	ao = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[1])), base.Ui32(h), base.Ui32(h+1)))
	if ao == h {
		goto j
	}
	aq = ao
	goto al
af:
	if I == 1073741822 {
		goto l
	}
	if as != 0 {
		C = i
		goto c
	}
	av = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[1])), base.Ui32(i), base.Ui32(i|1073741824)))
	if av == i {
		C = i
		goto c
	}
	ax = av
	goto ag
ai:
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[1]))))
	if P&2147483647 == 1073741823 {
		L = P
		N = N + 1
		goto ah
	}
	x = P
	B = J
	goto f
U:
	ay = b3
	goto V
W:
	az = Q
	goto X
x:
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32, int32))(m, aC, y)
	a = m.M
	b = m.StepsLeft
	du = *(*int64)(unsafe.Add(a, uint32(c)+64))
	dv = *(*int64)(unsafe.Add(a, uint32(c)+72))
	if du^-8565879936230797262|(dv^1355476939089681221) != 0 {
		aG = aB
		aH = 25335442
		goto z
	}
	aE = y + 4
	aF = 8
	goto y
A:
	S = -100
am:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[3]))))
	if T == 1 {
		goto an
	}
ao:
	if T == 0 {
		goto ap
	}
	aK = T
aq:
	U = aK
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U != 2 {
		goto ar
	}
as:
	cl = base.AtomicWait32(m, int32(0), int32(25945316), int32(2), int64(-1))
	V = -100
at:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 1
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[3]))))
	if W != aL {
		U = W
		goto m
	}
	if V != 0 {
		V = V + aL
		goto at
	}
	U = W
	goto m
an:
	if S != 0 {
		S = S + 1
		goto am
	}
	goto ao
n:
	goto B
ap:
	aI = 0
	aJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(aI), base.Ui32(int32(1))))
	if aJ == aI {
		goto n
	}
	aK = aJ
	goto aq
ar:
	cj = 0
	ck = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(int32(2))))
	if ck == cj {
		goto n
	}
	goto as
au:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+624)))
	switch cJ - 3 {
	case 0:
		goto av
	case 1:
		goto i
	default:
	}
aw:
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = bE
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = bF
	m.StepsLeft = b - 1
	Fn538(m, c+624, c+639, 8637528, c+592)
	a = m.M
	b = m.StepsLeft
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+624)))
	if cL != 3 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+628))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	bb = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc != 0 {
		goto ax
	}
ay:
	cM = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cM != 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto e
aB:
	cz = m.G0
	n = cz - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 111
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 25335788
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 25335844
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	cA = m.G0
	a1 = 16
	E = cA - a1
	m.G0 = E
	a2 = n + 20
	dy = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a2
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = dy
	cB = m.G0
	p = cB - a1
	m.G0 = p
	u = E + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a4&a0 != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	cG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+9)))
	m.StepsLeft = b - 1
	Fn535(m, p, 25335264, cG, cH, cI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dw = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, _consts[5]))))
	z = dw
aD:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == -1 {
		goto aB
	}
	ah = z + 1
	bz = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[5])), base.Ui64(z), base.Ui64(ah)))
	if z != bz {
		z = bz
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(aM))) = ah
	bA = ah
	goto D
E:
	if aP != 4 {
		goto au
	}
	co = m.G0
	l = co - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 25334948
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 25335036
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	cp = m.G0
	aR = 16
	D = cp - aR
	m.G0 = D
	aS = l + 20
	dx = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aS
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = dx
	cq = m.G0
	o = cq - aR
	m.G0 = o
	t = D + 4
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU&aQ != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	cv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+8)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+9)))
	m.StepsLeft = b - 1
	Fn535(m, o, 25335264, cv, cw, cx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	cr = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = int32(uint32(aU) >> 1)
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+9)))
	m.StepsLeft = b - 1
	Fn535(m, o, 25335236, cs, ct, cu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32))(m, aX)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto I
aC:
	cC = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = int32(uint32(a4) >> 1)
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+8)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+9)))
	m.StepsLeft = b - 1
	Fn535(m, p, 25335236, cD, cE, cF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+628))
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 != 0 {
		goto aF
	}
aG:
	cK = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if cK != 0 {
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto aw
aF:
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, a7)
	a = m.M
	b = m.StepsLeft
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
	goto aI
ax:
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32))(m, ba)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	goto aA
J:
	bd = 0
	be = 512
	bf = 25335116
	cN = m.G0
	e = cN - 32
	m.G0 = e
	if base.B2i32(uint32(bd) <= uint32(q))|base.B2i32(uint32(be) < uint32(q)) != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	bG = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | bG
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | bG
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, bf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = be
	bH = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | bH
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | bH
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, bf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	ad = 25335892
	cV = m.G0
	d = cV - 32
	m.G0 = d
	if uint32(j) <= uint32(g) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	bJ = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | bJ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | bJ
	m.StepsLeft = b - 1
	Fn197(m, 8389200, d+16, ad)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cP = m.G1
	g = q
	F = c - -64
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = m.G0
	r = cQ - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	m.StepsLeft = b - 1
	aa = Fn921(m, 2, r+8, 1, r+4)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto aN
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = cS
aO:
	m.G0 = r + 16
	if j == -1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	cT = 4
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(cT)
	if j != 0 {
		goto aQ
	}
	bj = 25335608
aR:
	dz = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(bg))) = dz
	goto M
o:
	if ac != 0 {
		g = ac
		F = bk
		goto aM
	}
	goto L
aQ:
	if uint32(g) < uint32(j) {
		goto aK
	}
	ac = g - j
	bk = j + F
	goto o
aN:
	cR = m.G1
	if aa == 76 {
		goto aS
	}
	bh = aa
aT:
	*(*int32)(unsafe.Add(a, uint32(cR+40))) = bh
	j = -1
	goto aO
aS:
	bh = 8
	goto aT
aP:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+11)) = uint8(ab)
	*(*uint16)(unsafe.Add(a, uint32(k)+9)) = uint16(ab)
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(ab)
	bi = *(*int32)(unsafe.Add(a, uint32(cP+40)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bi
	if bi == 27 {
		ac = g
		bk = F
		goto o
	}
	bj = k + 8
	goto aR
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	bK = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | bK
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | bK
	m.StepsLeft = b - 1
	Fn197(m, 8389257, d+16, ad)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	if base.B2i32(uint32(j) <= uint32(g))|base.B2i32(uint32(g) < uint32(g)) != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	bI = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | bI
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | bI
	m.StepsLeft = b - 1
	Fn197(m, 8389105, d+16, ad)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32))(m, bl)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
	goto Q
S:
	bq = 0
	c6 = int32(base.AtomicRmwXchgLane(unsafe.Add(a, _consts[6]), 255, base.Ui32(bq)))
	if c6 == bq {
		goto b
	}
	m.StepsLeft = b - 1
	Fn538(m, c - -64, c+639, 25335156, 157)
	a = m.M
	b = m.StepsLeft
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn539(m, c7, c8)
	a = m.M
	b = m.StepsLeft
	goto b
R:
	c2 = 1
	c3 = m.G0
	bp = 16
	w = c3 - bp
	m.G0 = w
	*(*uint8)(unsafe.Add(a, uint32(w)+7)) = uint8(c2)
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(w+7) | 300647710720
	m.StepsLeft = b - 1
	Fn538(m, c - -64, c+639, 8389316, w+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + bp
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn539(m, c4, c5)
	a = m.M
	b = m.StepsLeft
	goto b
u:
	af = 25945276
	if G&1073741823 == 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335376, 36, 25335412)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto v
a:
	goto p
aV:
	if G != -2147483648 {
		ag = G
		goto q
	}
	bs = -2147483648
	dd = 0
	bt = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[1])), base.Ui32(bs), base.Ui32(dd)))
	if bt != bs {
		ag = bt
		goto q
	}
	bu = 1
	de = 4
	df = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[7])), base.Ui32(bu)))
	dg = base.AtomicNotify(m, af, de, bu)
	goto a
q:
	if ag != 1073741824 {
		goto aW
	}
r:
	bx = 1073741824
	dl = 0
	dm = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[1])), base.Ui32(bx), base.Ui32(dl)))
	if dm != bx {
		goto a
	}
	dn = base.AtomicNotify(m, af, int32(0), int32(2147483647))
	goto p
aW:
	if ag != -1073741824 {
		goto a
	}
	bv = -1073741824
	dh = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[1])), base.Ui32(bv), base.Ui32(int32(1073741824))))
	if dh != bv {
		goto a
	}
	bw = 1
	di = 4
	dj = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[7])), base.Ui32(bw)))
	dk = base.AtomicNotify(m, af, di, bw)
	if dk != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn536(m *base.Module, l0 int32) {
	var f uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, v, i, j, c, w, x, y, z, A, d, B, C, D, o, E int32
	var F, G, H, Q, e, I, R, J, k, K, S, g, h, L, N, T int32
	var U, O, V, W, X, P, Y, Z, l, aa, ab, p, q, r, s, t int32
	var u int32
	var ac int64
	_ = ab
	n = -100
e:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)))))
	if v == 1073741823 {
		goto f
	}
g:
	i = v
	j = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j&1 == 0 {
		goto h
	}
	d = i
i:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1073741824
	C = d & B
	D = 0
	o = d & 1073741823
	E = 1073741821
	if base.B2i32(C == D)&base.B2i32(uint32(o-1) < uint32(E))|base.B2i32(uint32(d) < uint32(B))&base.B2i32(uint32(o) <= uint32(E)) == D {
		goto j
	}
	G = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(d), base.Ui32(d+1)))
	if G == d {
		goto c
	}
	H = G
k:
	d = H
	goto i
f:
	if n != 0 {
		n = n + 1
		goto e
	}
	goto g
l:
	m.StepsLeft = b
	return
c:
	goto l
a:
	aa = 0
	ab = base.AtomicWait32(m, l0, aa, l|1073741824, int64(-1))
	p = 1
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)))))
	if q&2147483647 != 1073741823 {
		i = q
		j = p
		goto b
	}
	r = q
	s = -100
m:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	if base.B2i32(s == t)|base.B2i32(r < t) == t {
		goto n
	}
	i = r
	j = p
	goto b
d:
	Q = m.G0
	e = Q - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25335324
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25335360
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	R = m.G0
	J = 16
	k = R - J
	m.G0 = k
	K = e + 20
	ac = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = ac
	S = m.G0
	g = S - J
	m.G0 = g
	h = k + 4
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N&I != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	m.StepsLeft = b - 1
	Fn535(m, g, 25335264, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = i
p:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 1073741823
	x = c & w
	if base.B2i32(1073741821 < uint32(x))|base.B2i32(uint32(w) < uint32(c)) == 0 {
		goto q
	}
	if x == 1073741822 {
		goto d
	}
	if c&1073741824 != 0 {
		l = c
		goto a
	}
	z = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(c), base.Ui32(c|1073741824)))
	if z == c {
		l = c
		goto a
	}
	A = z
r:
	c = A
	goto p
q:
	y = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(c), base.Ui32(c+1)))
	if y == c {
		goto c
	}
	A = y
	goto r
j:
	if o == 1073741822 {
		goto d
	}
	if C != 0 {
		l = d
		goto a
	}
	F = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(d), base.Ui32(d|1073741824)))
	if F == d {
		l = d
		goto a
	}
	H = F
	goto k
o:
	T = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = int32(uint32(N) >> 1)
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	m.StepsLeft = b - 1
	Fn535(m, g, 25335236, U, V, W)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)))))
	if u&2147483647 == 1073741823 {
		r = u
		s = s + 1
		goto m
	}
	i = u
	j = p
	goto b
}
func Fn538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, i, x, d, j, y, k, g, l, z, e, f, n int32
	var o, A, B, p, C, D, E, q, F, G, h, r, s, t, H int32
	var I, J, K int64
	u = m.G0
	c = u - 32
	m.G0 = c
	v = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	m.StepsLeft = b - 1
	w = Fn201(m, c+16, 25335052, l2, l3)
	a = m.M
	b = m.StepsLeft
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if w != 0 {
		goto b
	}
	if i != 3 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(h+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		goto c
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if H != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	K = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto a
b:
	if i != 4 {
		goto g
	}
	x = m.G0
	d = x - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25334948
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25335036
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	y = m.G0
	k = 16
	g = y - k
	m.G0 = g
	l = d + 20
	J = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = J
	z = m.G0
	e = z - k
	m.G0 = e
	f = g + 4
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o&j != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	m.StepsLeft = b - 1
	Fn535(m, e, 25335264, E, F, G)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(o) >> 1)
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	m.StepsLeft = b - 1
	Fn535(m, e, 25335236, B, C, D)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn540(m *base.Module) int32 {
	var i uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, aZ, g, q, a0, W, r, X, a1, c, Y, Z, D, s, a2, aa int32
	var k, ab, ac, ad, ae, af, t, ag, ah, ai, aj, ak, u, al, am, an int32
	var ao, ap, aq, h, ar, v, a3, as, at, au, w, a4, a5, E, av, l int32
	var x, d, aw, ax, ay, az, aA, e, aB, aC, aD, F, aE, aF, aG, aH int32
	var y, a6, a7, G, H, I, J, K, L, N, j, z, f, n, aI, a8 int32
	var A, O, aJ, a9, aK, aL, ba, bb, bc, P, aM, bd, aN, be, bf, bg int32
	var aO, bh, bi, bj, aP, aQ, aR, bk, B, bl, aS, bm, aT, aU, bn, aV int32
	var aW, aX, Q, bo, R, S, T, o, p, aY, U, C int32
	_, _, _, _, _ = a7, bb, bc, bf, bj
	V = 0
	aZ = m.G0
	g = aZ - 16
	m.G0 = g
	q = 3
	a0 = base.AtomicLoad32_8u(m, int32(25945272), V)
	W = a0 - 1
	if uint32(W&255) < uint32(q) {
		C = W
		goto c
	}
	r = g + 4
	X = 0
	a1 = m.G0
	c = a1 - 384
	m.G0 = c
	Y = 14
	base.MemoryCopy(m, c, int32(25335428), Y)
	*(*uint8)(unsafe.Add(b, uint32(c+Y))) = uint8(X)
	Z = (c + 3) & -4
	if c != Z {
		goto q
	}
	k = X
r:
	ab = 16843008
	ac = k + c
	ad = *(*int32)(unsafe.Add(b, uint32(ac)))
	ae = *(*int32)(unsafe.Add(b, uint32(ac+4)))
	af = -2139062144
	if (ab-ad|ad)&(ab-ae|ae)&af != af {
		goto s
	}
	t = k | 8
	if 7 < uint32(t) {
		h = t
		goto d
	}
	ag = 16843008
	ah = t + c
	ai = *(*int32)(unsafe.Add(b, uint32(ah)))
	aj = *(*int32)(unsafe.Add(b, uint32(ah+4)))
	ak = -2139062144
	if (ag-ai|ai)&(ag-aj|aj)&ak != ak {
		h = t
		goto d
	}
	u = k | 16
	if 7 < uint32(u) {
		h = u
		goto d
	}
	al = 16843008
	am = u + c
	an = *(*int32)(unsafe.Add(b, uint32(am)))
	ao = *(*int32)(unsafe.Add(b, uint32(am+4)))
	ap = -2139062144
	if (al-an|an)&(al-ao|ao)&ap == ap {
		goto t
	}
	aq = u
u:
	h = aq
d:
	if h == 15 {
		goto a
	}
	ar = h + c
	v = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(v+ar))))
	if a3 != 0 {
		goto w
	}
	at = h + v
	au = ar
x:
	if at != 14 {
		goto a
	}
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[8]))))
	if uint32(w) <= 1073741821 {
		goto y
	}
z:
	a5 = 25945296
	E = -100
A:
	i++
	if i&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[8]))))
	if av == 1073741823 {
		goto B
	}
C:
	l = av
	x = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x&1 == 0 {
		goto D
	}
	e = l
E:
	i++
	if i&8191 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = 1073741824
	aC = e & aB
	aD = 0
	F = e & 1073741823
	aE = 1073741821
	if base.B2i32(aC == aD)&base.B2i32(uint32(F-1) < uint32(aE))|base.B2i32(uint32(e) < uint32(aB))&base.B2i32(uint32(F) <= uint32(aE)) == aD {
		goto F
	}
	aG = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[8])), base.Ui32(e), base.Ui32(e+1)))
	if aG == e {
		goto i
	}
	aH = aG
G:
	e = aH
	goto E
c:
	m.G0 = g + 16
	m.StepsLeft = a
	return C
H:
	B = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if B == -2147483648 {
		goto I
	}
	bl = *(*int32)(unsafe.Add(b, uint32(g)+12))
	switch bl - 1 {
	case 0:
		goto J
	default:
	case 3:
		goto K
	}
j:
	aX = 1
	Q = 0
	if B == Q {
		o = Q
		p = aX
		goto e
	}
	bo = *(*int32)(unsafe.Add(b, uint32(g)+8))
	R = bo
	S = Q
	T = aX
k:
	m.StepsLeft = a - 1
	Fn1062(m, R)
	b = m.M
	a = m.StepsLeft
	o = S
	p = T
e:
	aY = 0
	U = int32(base.AtomicRmwCmpxchgLane(unsafe.Add(b, _consts[9]), 255, base.Ui32(aY), base.Ui32(p)))
	if U == aY {
		C = o
		goto c
	}
	if 4 <= uint32(U) {
		C = 3
		goto c
	}
	C = int32(base.Ui32(int32(33619971)) >> (uint(U<<3&248) % 32))
	goto c
L:
	m.StepsLeft = a - 1
	Fn193(m, 1, j)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = c + 384
	goto H
a:
	*(*int32)(unsafe.Add(b, uint32(r))) = -2147483648
	goto l
q:
	D = Z - c
	s = V
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(s+c))))
	if a2 == 0 {
		at = s
		au = D
		goto x
	}
	aa = s + 1
	if D != aa {
		s = aa
		goto M
	}
	k = D
	goto r
s:
	h = k
	goto d
t:
	aq = k | 24
	goto u
w:
	as = v + 1
	if 15-h != as {
		v = as
		goto v
	}
	goto a
m:
	m.StepsLeft = a - 1
	N = Fn926(m, c)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		goto N
	}
	m.StepsLeft = a - 1
	j = Fn1018(m, N)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto O
	}
	m.StepsLeft = a - 1
	z = Fn1061(m, j)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto L
	}
	if j == 0 {
		f = j
		n = z
		goto h
	}
	base.MemoryCopy(m, z, N, j)
	f = j
	n = z
h:
	aI = 1
	a8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, _consts[8])), base.Ui32(aI)))
	A = a8 - aI
	if A&-1073741825 == -2147483648 {
		goto P
	}
Q:
	if f != -2147483647 {
		goto R
	}
	if n&255 != 3 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(b, uint32(f)))
	aQ = *(*int32)(unsafe.Add(b, uint32(f+4)))
	aR = *(*int32)(unsafe.Add(b, uint32(aQ)))
	if aR != 0 {
		goto S
	}
T:
	bk = *(*int32)(unsafe.Add(b, uint32(aQ)+4))
	if bk != 0 {
		goto U
	}
V:
	m.StepsLeft = a - 1
	Fn1062(m, f)
	b = m.M
	a = m.StepsLeft
	goto a
y:
	a4 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[8])), base.Ui32(w), base.Ui32(w+1)))
	if a4 == w {
		goto m
	}
	goto z
B:
	if E != 0 {
		E = E + 1
		goto A
	}
	goto C
i:
	goto m
f:
	a6 = 0
	a7 = base.AtomicWait32(m, a5, a6, y|1073741824, int64(-1))
	G = 1
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[8]))))
	if H&2147483647 != 1073741823 {
		l = H
		x = G
		goto g
	}
	I = H
	J = -100
W:
	i++
	if i&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 0
	if base.B2i32(J == K)|base.B2i32(I < K) == K {
		goto X
	}
	l = I
	x = G
	goto g
n:
	m.StepsLeft = a - 1
	Fn197(m, 25335324, 73, 25335360)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	d = l
Y:
	i++
	if i&8191 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = 1073741823
	ax = d & aw
	if base.B2i32(1073741821 < uint32(ax))|base.B2i32(uint32(aw) < uint32(d)) == 0 {
		goto Z
	}
	if ax == 1073741822 {
		goto n
	}
	if d&1073741824 != 0 {
		y = d
		goto f
	}
	az = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[8])), base.Ui32(d), base.Ui32(d|1073741824)))
	if az == d {
		y = d
		goto f
	}
	aA = az
aa:
	d = aA
	goto Y
Z:
	ay = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[8])), base.Ui32(d), base.Ui32(d+1)))
	if ay == d {
		goto i
	}
	aA = ay
	goto aa
F:
	if F == 1073741822 {
		goto n
	}
	if aC != 0 {
		y = e
		goto f
	}
	aF = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[8])), base.Ui32(e), base.Ui32(e|1073741824)))
	if aF == e {
		y = e
		goto f
	}
	aH = aF
	goto G
X:
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[8]))))
	if L&2147483647 == 1073741823 {
		I = L
		J = J + 1
		goto W
	}
	l = L
	x = G
	goto g
N:
	f = -2147483648
	n = au
	goto h
O:
	f = 0
	n = 1
	goto h
P:
	O = 25945296
	if A&1073741823 == 0 {
		goto ab
	}
	m.StepsLeft = a - 1
	Fn301(m, 25335376, 36, 25335412)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto Q
b:
	goto o
ab:
	if A != -2147483648 {
		P = A
		goto p
	}
	aJ = -2147483648
	a9 = 0
	aK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[8])), base.Ui32(aJ), base.Ui32(a9)))
	if aK != aJ {
		P = aK
		goto p
	}
	aL = 1
	ba = 4
	bb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(b, _consts[10])), base.Ui32(aL)))
	bc = base.AtomicNotify(m, O, ba, aL)
	goto b
p:
	if P != 1073741824 {
		goto ac
	}
ad:
	aO = 1073741824
	bh = 0
	bi = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[8])), base.Ui32(aO), base.Ui32(bh)))
	if bi != aO {
		goto b
	}
	bj = base.AtomicNotify(m, O, int32(0), int32(2147483647))
	goto o
ac:
	if P != -1073741824 {
		goto b
	}
	aM = -1073741824
	bd = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, _consts[8])), base.Ui32(aM), base.Ui32(int32(1073741824))))
	if bd != aM {
		goto b
	}
	aN = 1
	be = 4
	bf = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(b, _consts[10])), base.Ui32(aN)))
	bg = base.AtomicNotify(m, O, be, aN)
	if bg != 0 {
		goto b
	}
	goto ad
R:
	*(*int32)(unsafe.Add(b, uint32(r)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(r))) = f
	goto l
S:
	m.StepsLeft = a - 1
	m.T0[aR].(func(*base.Module, int32))(m, aP)
	b = m.M
	a = m.StepsLeft
	goto T
U:
	m.StepsLeft = a - 1
	Fn1062(m, aP)
	b = m.M
	a = m.StepsLeft
	goto V
I:
	o = 2
	p = q
	goto e
K:
	aU = *(*int32)(unsafe.Add(b, uint32(g)+8))
	bn = *(*int32)(unsafe.Add(b, uint32(aU)))
	if bn != 1819047270 {
		goto j
	}
	aV = 2
	aW = 1
	if B != 0 {
		R = aU
		S = aW
		T = aV
		goto k
	}
	o = aW
	p = aV
	goto e
J:
	aS = *(*int32)(unsafe.Add(b, uint32(g)+8))
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if bm != 48 {
		goto j
	}
	aT = 2
	if B != 0 {
		R = aS
		S = aT
		T = q
		goto k
	}
	o = aT
	p = q
	goto e
}
func Fn542(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, f, d, a int32
	e = l2
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	*(*uint8)(unsafe.Add(c, uint32(a)+7)) = uint8(e)
	*(*int64)(unsafe.Add(c, uint32(a)+8)) = base.I64_extend_i32_u(a+7) | 300647710720
	m.StepsLeft = b - 1
	Fn538(m, l0, l1, 8389316, a+8)
	c = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return
}
func Fn603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var jt, V, aN, e, aO, aP, j, aQ, aR, b, da, W, aS, eA, aT, aU int32
	var y, db, eB, dc, dd, de, df, dg, dh, aV, eC, eD, eE, eF, eG, di int32
	var dj, aW, dk, aX, eH, eI, dl, k, eJ, dm, eK, eL, eM, ju, l, eN int32
	var eO, dn, eP, eQ, do, z, dp, eR, eS, eT, eU, eV, eW, eX, eY, dq int32
	var dr, ds, dt, du, eZ, e0, e1, e2, aY, e3, dv, e4, dw, X, dx, e5 int32
	var e6, dy, dz, e7, e8, dA, e9, fa, Y, dB, dC, fb, fc, fd, fe, aZ int32
	var ff, fg, jv, fh, fi, n, dD, a0, fj, fk, fl, dE, dF, fm, dG, dH int32
	var dI, fn, fo, fp, g, jw, u, jx, jy, jz, jA, fq, Z, fr, A, fs int32
	var dJ, v, ft, dK, a1, dL, dM, fu, aa, fv, a2, dN, dO, B, fw, dP int32
	var o, fx, dQ, ab, fy, a3, dR, fz, a4, a5, C, D, fA, fB, fC, dS int32
	var fD, ac, fE, ad, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, a6, ae int32
	var fP, fQ, fR, E, fS, fT, dT, dU, af, fU, ag, fV, fW, F, fX, fY int32
	var dV, fZ, f0, f1, jB, f2, f3, jC, f4, dW, ah, f5, dX, f6, ai, dY int32
	var f7, dZ, a7, f8, h, jD, f9, a8, a9, G, jE, ga, gb, gc, d0, aj int32
	var d1, d2, d3, d4, d5, ba, gd, ge, gf, gg, gh, gi, gj, w, d, gk int32
	var bb, bc, H, jF, gl, gm, d6, ak, d7, d8, d9, ea, eb, bd, gn, gp int32
	var gq, gr, gs, gt, gu, I int32
	var gv, gw, be, bf, gx, gy, bg, bh, gz, bi, bj, gA, jG, gB, bk, bl int64
	var gC, gD, bm, bn, gE, bo, al, gF, gG, bp, bq, gH, br, am, gI, gJ int64
	var bs, bt, gK, gL, bu, bv, gM, gN, bw, bx, gO, by, bz, gP, jH, gQ int64
	var bA, bB, gR, bC, an, ao, J, gS, bD, bE, gT, bF, ap, gU, gV, ec int64
	var gW, gX, gY, ed, gZ, g0, g1, jI, jJ, g2, ee, g3, ef, jK, jL, g4 int64
	var g5, eg, g6, eh, g7, aq, g8, jM, jN, g9, ha, ei, jO, jP, hb, hc int64
	var jQ, ar, as, hd, he, jR, hf, ej, hg, ek, hh, p, bG, hi, hj, bH int64
	var bI, hk, jS, bJ, at, hl, jT, hm, bK, bL, hn, ho, bM, bN, hp, jU int64
	var bO, au, hq, jV, hr, bP, bQ, hs, ht, bR, bS, hu, jW, bT, av, hv int64
	var bU, jX, aw, ax, q, hw, K, hx, hy, el, jY, bV, hz, hA, bW, bX int64
	var hB, jZ, bY, ay, hC, j0, hD, r, j1, j2, j3, j4, j5, j6, j7, hE int64
	var hF, hG, hH, j8, em, f, j9, ka, kb, kc, kd, ke, en, eo, hI, L int64
	var hJ, kf, kg, kh, ki, hK, hL, bZ, hM, N, hN, kj, kk, kl, km, hO int64
	var hP, b0, hQ, b1, b2, kn, ko, hR, b3, b4, x, i, hS, hT, hU, hV int64
	var b5, O, hW, kp, kq, kr, ks, ep, eq, hX, hY, er, hZ, h0, kt, h1 int64
	var h2, h3, es, b6, h4, h5, h6, b7, P, h7, ku, kv, kw, kx, et, eu int64
	var h8, h9, ev, ia, ib, ky, ic, id, ie, az, ig, b8, b9, kz, kA, ih int64
	var ca, cb, aA, Q, ew, ii, ij, kB, kC, ex, ik, il, im, kD, kE, kF int64
	var in, io, cc, cd, ip, iq, ce, cf, ir, cg, ch, is, kG, it, ci, cj int64
	var iu, iv, ck, cl, iw, cm, aB, ix, iy, cn, co, iz, cp, aC, iA, iB int64
	var cq, cr, iC, iD, cs, ct, iE, iF, cu, cv, iG, cw, cx, iH, kH, iI int64
	var cy, cz, iJ, cA, aD, aE, R, iK, cB, cC, iL, cD, aF, iM, iN, cE int64
	var cF, aG, s, iO, S, iP, iQ, iR, ey, iS, iT, iU, iV, iW, cG, cH int64
	var iX, iY, cI, cJ, iZ, cK, cL, i0, kI, i1, cM, cN, i2, i3, cO, cP int64
	var i4, cQ, aH, i5, i6, cR, cS, i7, cT, aI, i8, i9, cU, cV, ja, jb int64
	var cW, cX, jc, jd, cY, cZ, je, c0, c1, jf, kJ, jg, c2, c3, jh, c4 int64
	var aJ, aK, T, ji, c5, c6, jj, c7, aL, jk, jl, c8, c9, aM, t, jm int64
	var U, jn, jo, jp, ez, jq, jr, js int64
	_, _, _, _, _, _, _, _, _ = jv, jw, jx, jy, jz, jA, jB, jE, jF
	jt = m.G0
	V = jt - 16
	m.G0 = V
	aN = l0
	e = l1
	aO = l2
	aP = l3
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = e - 8
	aQ = e - 24
	aR = e - 16
	b = aN
	da = aO
	W = aP
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = (e - b) >> 3
	switch aS {
	case 0, 1:
		goto a
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	default:
	}
	if aS <= 23 {
		goto A
	}
	if da == 0 {
		goto B
	}
	g = b + aS<<2&-8
	p = *(*int64)(unsafe.Add(a, uint32(j)))
	if 129 <= uint32(aS) {
		goto C
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(p) < uint64(bV) {
		goto D
	}
	hz = p
E:
	*(*int64)(unsafe.Add(a, uint32(j))) = hz
	if uint64(bV) < uint64(p) {
		goto F
	}
	hA = p
G:
	*(*int64)(unsafe.Add(a, uint32(b))) = hA
	bW = *(*int64)(unsafe.Add(a, uint32(j)))
	bX = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(bX) < uint64(bW) {
		goto H
	}
	hB = bX
I:
	*(*int64)(unsafe.Add(a, uint32(j))) = hB
	jZ = *(*int64)(unsafe.Add(a, uint32(g)))
	bY = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(bW) < uint64(bX) {
		goto J
	}
	ay = bX
K:
	jA = base.B2i32(uint64(ay) < uint64(bY))
	if uint64(ay) < uint64(bY) {
		goto L
	}
	hC = bY
M:
	*(*int64)(unsafe.Add(a, uint32(g))) = hC
	j0 = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(ay) < uint64(bY) {
		goto N
	}
	hD = ay
O:
	*(*int64)(unsafe.Add(a, uint32(b))) = hD
P:
	fq = 1
	Z = da - fq
	fr = W & fq
	if fr != 0 {
		goto i
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	j1 = *(*int64)(unsafe.Add(a, uint32(b-8)))
	if uint64(j1) < uint64(r) {
		goto i
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(j2) <= uint64(r) {
		goto Q
	}
	fs = b
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dJ = fs + 8
	j4 = *(*int64)(unsafe.Add(a, uint32(dJ)))
	if uint64(j4) <= uint64(r) {
		fs = dJ
		goto R
	}
	v = dJ
j:
	if uint32(v) < uint32(e) {
		goto S
	}
	a1 = e
T:
	if uint32(v) < uint32(a1) {
		goto U
	}
	dN = v
V:
	dO = dN - 8
	if dO != b {
		goto W
	}
X:
	*(*int64)(unsafe.Add(a, uint32(dO))) = r
	b = dN
	da = Z
	W = 0
	goto v
Y:
	m.G0 = V + 16
	m.StepsLeft = c
	return
a:
	goto Y
Z:
	em = 0
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	j9 = *(*int64)(unsafe.Add(a, uint32(e-8)))
	if uint64(j9) <= uint64(f) {
		goto aa
	}
	fw = b
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dP = fw + 8
	kb = *(*int64)(unsafe.Add(a, uint32(dP)))
	if uint64(kb) <= uint64(f) {
		fw = dP
		goto ab
	}
	o = dP
k:
	if uint32(o) < uint32(e) {
		goto ac
	}
	ab = e
ad:
	fy = base.B2i32(uint32(ab) <= uint32(o))
	if fy == 0 {
		goto ae
	}
	a3 = o
af:
	dR = ab - 8
	fz = dR - a3
	if 1009 <= fz {
		goto ag
	}
	hS = em
	fJ = a3
	fK = 1
	fL = dR
	fM = fz >> 3
ah:
	fN = fM + 1
	fO = base.I32_div_s(fN, int32(2))
	hT = hS
	a6 = fJ
	ae = fO
	fP = fK
	fQ = fL
	fR = fN - fO
ai:
	if ae <= 0 {
		goto aj
	}
	hU = base.I64_extend_i32_u(ae)
	hV = hU & 3
	b5 = 0
	if 4 <= uint32(ae) {
		goto ak
	}
	hX = b5
	hY = b5
	fT = a6
al:
	er = hX
	hZ = hY
	h0 = hV
	dT = fT
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kt = *(*int64)(unsafe.Add(a, uint32(dT)))
	h1 = base.I64_extend_i32_u(base.B2i32(uint64(f) <= uint64(kt)))<<(uint(er)%64) | hZ
	h2 = 1
	h3 = h0 - h2
	if h3 != 0 {
		er = er + h2
		hZ = h1
		h0 = h3
		dT = dT + 8
		goto am
	}
	es = h1
l:
	b6 = es
	h4 = hT
	dU = a6
	af = fR
	fU = fP
	ag = fQ
	fV = ae
an:
	fW = 0
	if base.B2i32(fU == fW)|base.B2i32(af <= fW) != 0 {
		az = h4
		goto m
	}
	h5 = base.I64_extend_i32_u(af)
	h6 = h5 & 3
	b7 = 0
	if 4 <= uint32(af) {
		goto ao
	}
	h8 = b7
	h9 = b7
	fY = ag
ap:
	ev = h8
	ia = h9
	ib = h6
	dV = fY
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ky = *(*int64)(unsafe.Add(a, uint32(dV)))
	ic = base.I64_extend_i32_u(base.B2i32(uint64(ky) < uint64(f)))<<(uint(ev)%64) | ia
	id = 1
	ie = ib - id
	if ie != 0 {
		ev = ev + id
		ia = ic
		ib = ie
		dV = dV - 8
		goto aq
	}
	az = ic
m:
	ig = 0
	if base.B2i32(b6 == ig)|base.B2i32(az == ig) != 0 {
		aA = b6
		Q = az
		goto n
	}
	b8 = b6
	b9 = az
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fZ = 3
	f0 = dU + base.I32_wrap_i64(base.I64_ctz(b8))<<(uint(fZ)%32)
	kz = *(*int64)(unsafe.Add(a, uint32(f0)))
	f1 = ag - base.I32_wrap_i64(base.I64_ctz(b9))<<(uint(fZ)%32)
	kA = *(*int64)(unsafe.Add(a, uint32(f1)))
	*(*int64)(unsafe.Add(a, uint32(f0))) = kA
	*(*int64)(unsafe.Add(a, uint32(f1))) = kz
	ih = 1
	ca = (b8 - ih) & b8
	cb = (b9 - ih) & b9
	if cb == 0 {
		aA = ca
		Q = cb
		goto n
	}
	if ca != 0 {
		b8 = ca
		b9 = cb
		goto ar
	}
	aA = ca
	Q = cb
n:
	jB = base.B2i32(Q == 0)
	if Q == 0 {
		goto as
	}
	f2 = 0
at:
	f3 = ag - f2<<3
	jC = base.B2i32(aA == 0)
	if aA == 0 {
		goto au
	}
	f4 = 0
av:
	dW = dU + f4<<3
	if jC == 0 {
		goto aw
	}
	if Q == 0 {
		dZ = dW
		goto o
	}
	ex = Q
	ai = dW
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ik = -1
	il = base.I64_clz(ex)
	im = ex & (ik<<(uint(il^63)%64) ^ ik)
	dY = f3 + base.I32_wrap_i64(il)<<3 - 504
	if dY != ai {
		goto ay
	}
az:
	f7 = ai + 8
	if base.B2i32(im == 0) == 0 {
		ex = im
		ai = f7
		goto ax
	}
	dZ = f7
o:
	a7 = dZ - 8
	if a7 != b {
		goto aA
	}
aB:
	f8 = V + 4
	*(*int32)(unsafe.Add(a, uint32(f8))) = a7
	*(*int64)(unsafe.Add(a, uint32(a7))) = f
	*(*uint8)(unsafe.Add(a, uint32(f8)+4)) = uint8(fy)
	h = *(*int32)(unsafe.Add(a, uint32(V)+4))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if jD != 1 {
		goto p
	}
	switch (h - b) >> 3 {
	case 0, 1:
		goto d
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(cF) < uint64(cE) {
		goto aG
	}
	aG = cF
aH:
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(s) < uint64(aG) {
		goto aI
	}
	iO = s
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iO
	if uint64(cE) < uint64(cF) {
		goto aK
	}
	S = cF
aL:
	jE = base.B2i32(uint64(s) < uint64(S))
	if uint64(s) < uint64(S) {
		goto aM
	}
	iP = S
aN:
	*(*int64)(unsafe.Add(a, uint32(b))) = iP
	if uint64(aG) < uint64(s) {
		goto aO
	}
	iQ = s
aP:
	if uint64(s) < uint64(S) {
		goto aQ
	}
	iR = iQ
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iR
	ga = b + 24
	if ga == h {
		goto d
	}
	gb = 16
	d0 = b + gb
	d1 = ga
	d3 = gb
	d5 = 0
	gc = d0
	aj = d1
	d2 = d3
	d4 = d5
aS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ey = *(*int64)(unsafe.Add(a, uint32(aj)))
	iS = *(*int64)(unsafe.Add(a, uint32(gc)))
	if uint64(iS) <= uint64(ey) {
		gh = d4
		goto q
	}
	iT = iS
	ba = d2
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(b+ba+8))) = iT
	if ba == 0 {
		gf = b
		goto aU
	}
	gd = ba - 8
	ge = gd + b
	iU = *(*int64)(unsafe.Add(a, uint32(ge)))
	if uint64(ey) < uint64(iU) {
		iT = iU
		ba = gd
		goto aT
	}
	gf = ge + 8
aU:
	*(*int64)(unsafe.Add(a, uint32(gf))) = ey
	gg = d4 + 1
	if gg != 8 {
		gh = gg
		goto q
	}
	w = base.B2i32(aj+8 == h)
b:
	d = h + 8
	switch (e - d) >> 3 {
	case 0, 1:
		goto e
	case 2:
		goto aV
	case 3:
		goto aW
	case 4:
		goto aX
	case 5:
		goto aY
	default:
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if uint64(c9) < uint64(c8) {
		goto aZ
	}
	aM = c9
a0:
	t = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(t) < uint64(aM) {
		goto a1
	}
	jm = t
a2:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = jm
	if uint64(c8) < uint64(c9) {
		goto a3
	}
	U = c9
a4:
	jF = base.B2i32(uint64(t) < uint64(U))
	if uint64(t) < uint64(U) {
		goto a5
	}
	jn = U
a6:
	*(*int64)(unsafe.Add(a, uint32(d))) = jn
	if uint64(aM) < uint64(t) {
		goto a7
	}
	jo = t
a8:
	if uint64(t) < uint64(U) {
		goto a9
	}
	jp = jo
ba:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = jp
	gl = h + 32
	if gl == e {
		goto e
	}
	d6 = h + 24
	d7 = gl
	d9 = 16
	eb = 0
	gm = d6
	ak = d7
	d8 = d9
	ea = eb
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ez = *(*int64)(unsafe.Add(a, uint32(ak)))
	jq = *(*int64)(unsafe.Add(a, uint32(gm)))
	if uint64(jq) <= uint64(ez) {
		gs = ea
		goto r
	}
	jr = jq
	bd = d8
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(d+bd+8))) = jr
	if bd == 0 {
		gq = d
		goto bd
	}
	gn = bd - 8
	gp = gn + d
	js = *(*int64)(unsafe.Add(a, uint32(gp)))
	if uint64(ez) < uint64(js) {
		jr = js
		bd = gn
		goto bc
	}
	gq = gp + 8
bd:
	*(*int64)(unsafe.Add(a, uint32(gq))) = ez
	gr = ea + 1
	if gr != 8 {
		gs = gr
		goto r
	}
	I = base.B2i32(ak+8 == e)
c:
	if I != 0 {
		goto be
	}
	if w == 0 {
		goto p
	}
	aN = d
	aO = Z
	aP = W
	goto f
z:
	bs = *(*int64)(unsafe.Add(a, uint32(b)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(bt) < uint64(bs) {
		goto bf
	}
	gK = bt
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gK
	if uint64(bs) < uint64(bt) {
		goto bh
	}
	gL = bt
bi:
	*(*int64)(unsafe.Add(a, uint32(b))) = gL
	y = e - 8
	bu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bv = *(*int64)(unsafe.Add(a, uint32(y)))
	if uint64(bv) < uint64(bu) {
		goto bj
	}
	gM = bv
bk:
	*(*int64)(unsafe.Add(a, uint32(y))) = gM
	if uint64(bu) < uint64(bv) {
		goto bl
	}
	gN = bv
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gN
	bw = *(*int64)(unsafe.Add(a, uint32(y)))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(bx) < uint64(bw) {
		goto bn
	}
	gO = bx
bo:
	*(*int64)(unsafe.Add(a, uint32(y))) = gO
	if uint64(bw) < uint64(bx) {
		goto bp
	}
	by = bx
bq:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(bz) < uint64(by) {
		goto br
	}
	gP = bz
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gP
	jH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(by) < uint64(bz) {
		goto bt
	}
	gQ = bz
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gQ
	bA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(y)))
	if uint64(bB) < uint64(bA) {
		goto bv
	}
	gR = bB
bw:
	*(*int64)(unsafe.Add(a, uint32(y))) = gR
	bC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	an = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(an) < uint64(bC) {
		goto bx
	}
	ao = an
by:
	if uint64(bA) < uint64(bB) {
		goto bz
	}
	J = bB
bA:
	if uint64(J) < uint64(ao) {
		goto bB
	}
	gS = J
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gS
	bD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(bC) < uint64(an) {
		goto bD
	}
	bE = an
bE:
	if uint64(bE) < uint64(bD) {
		goto bF
	}
	gT = bD
bG:
	*(*int64)(unsafe.Add(a, uint32(b))) = gT
	if uint64(ao) < uint64(J) {
		goto bH
	}
	bF = J
bI:
	if uint64(bD) < uint64(bE) {
		goto bJ
	}
	ap = bD
bK:
	if uint64(ap) < uint64(bF) {
		goto bL
	}
	gU = ap
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gU
	if uint64(bF) < uint64(ap) {
		goto bN
	}
	gV = ap
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gV
	goto a
y:
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(bl) < uint64(bk) {
		goto bP
	}
	gC = bl
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gC
	if uint64(bk) < uint64(bl) {
		goto bR
	}
	gD = bl
bS:
	*(*int64)(unsafe.Add(a, uint32(b))) = gD
	aU = e - 8
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(aU)))
	if uint64(bn) < uint64(bm) {
		goto bT
	}
	gE = bn
bU:
	*(*int64)(unsafe.Add(a, uint32(aU))) = gE
	bo = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(bm) < uint64(bn) {
		goto bV
	}
	al = bn
bW:
	if uint64(al) < uint64(bo) {
		goto bX
	}
	gF = al
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gF
	if uint64(bo) < uint64(al) {
		goto bZ
	}
	gG = al
b0:
	*(*int64)(unsafe.Add(a, uint32(b))) = gG
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int64)(unsafe.Add(a, uint32(aU)))
	if uint64(bq) < uint64(bp) {
		goto b1
	}
	gH = bq
b2:
	*(*int64)(unsafe.Add(a, uint32(aU))) = gH
	br = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(bp) < uint64(bq) {
		goto b3
	}
	am = bq
b4:
	if uint64(am) < uint64(br) {
		goto b5
	}
	gI = am
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gI
	if uint64(br) < uint64(am) {
		goto b7
	}
	gJ = am
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gJ
	goto a
x:
	aT = e - 8
	be = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(aT)))
	if uint64(bf) < uint64(be) {
		goto b9
	}
	gx = bf
ca:
	*(*int64)(unsafe.Add(a, uint32(aT))) = gx
	if uint64(be) < uint64(bf) {
		goto cb
	}
	gy = bf
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gy
	bg = *(*int64)(unsafe.Add(a, uint32(aT)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(bh) < uint64(bg) {
		goto cd
	}
	gz = bh
ce:
	*(*int64)(unsafe.Add(a, uint32(aT))) = gz
	if uint64(bg) < uint64(bh) {
		goto cf
	}
	bi = bh
cg:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(bj) < uint64(bi) {
		goto ch
	}
	gA = bj
ci:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gA
	jG = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(bi) < uint64(bj) {
		goto cj
	}
	gB = bj
ck:
	*(*int64)(unsafe.Add(a, uint32(b))) = gB
	goto a
w:
	eA = e - 8
	gv = *(*int64)(unsafe.Add(a, uint32(eA)))
	gw = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(gw) <= uint64(gv) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = gv
	*(*int64)(unsafe.Add(a, uint32(eA))) = gw
	goto a
b9:
	gx = be
	goto ca
cb:
	gy = be
	goto cc
cd:
	gz = bg
	goto ce
cf:
	bi = bg
	goto cg
ch:
	gA = bi
	goto ci
cj:
	gB = jG
	goto ck
bP:
	gC = bk
	goto bQ
bR:
	gD = bk
	goto bS
bT:
	gE = bm
	goto bU
bV:
	al = bm
	goto bW
bX:
	gF = bo
	goto bY
bZ:
	gG = bo
	goto b0
b1:
	gH = bp
	goto b2
b3:
	am = bp
	goto b4
b5:
	gI = br
	goto b6
b7:
	gJ = br
	goto b8
bf:
	gK = bs
	goto bg
bh:
	gL = bs
	goto bi
bj:
	gM = bu
	goto bk
bl:
	gN = bu
	goto bm
bn:
	gO = bw
	goto bo
bp:
	by = bw
	goto bq
br:
	gP = by
	goto bs
bt:
	gQ = jH
	goto bu
bv:
	gR = bA
	goto bw
bx:
	ao = bC
	goto by
bz:
	J = bA
	goto bA
bB:
	gS = ao
	goto bC
bD:
	bE = bC
	goto bE
bF:
	gT = an
	goto bG
bH:
	bF = ao
	goto bI
bJ:
	ap = bE
	goto bK
bL:
	gU = bF
	goto bM
bN:
	gV = J
	goto bO
A:
	db = b + 8
	eB = base.B2i32(b == e) | base.B2i32(db == e)
	if W&1 != 0 {
		goto cl
	}
	if eB != 0 {
		goto a
	}
	dj = b
	dk = db
	di = dj
	aW = dk
cm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ed = *(*int64)(unsafe.Add(a, uint32(di)+8))
	gZ = *(*int64)(unsafe.Add(a, uint32(di)))
	if uint64(ed) < uint64(gZ) {
		goto cn
	}
co:
	eI = aW + 8
	if e != eI {
		dj = aW
		dk = eI
		di = dj
		aW = dk
		goto cm
	}
	goto a
cl:
	if eB != 0 {
		goto a
	}
	dd = 0
	df = b
	dh = db
	dc = dd
	de = df
	dg = dh
cp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ec = *(*int64)(unsafe.Add(a, uint32(de)+8))
	gW = *(*int64)(unsafe.Add(a, uint32(de)))
	if uint64(ec) < uint64(gW) {
		goto cq
	}
cr:
	eF = 8
	eG = dg + eF
	if e != eG {
		dd = dc + eF
		df = dg
		dh = eG
		dc = dd
		de = df
		dg = dh
		goto cp
	}
	goto a
cq:
	gX = gW
	aV = dc
cs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(b+aV+8))) = gX
	if aV == 0 {
		eE = b
		goto ct
	}
	eC = aV - 8
	eD = eC + b
	gY = *(*int64)(unsafe.Add(a, uint32(eD)))
	if uint64(ec) < uint64(gY) {
		gX = gY
		aV = eC
		goto cs
	}
	eE = eD + 8
ct:
	*(*int64)(unsafe.Add(a, uint32(eE))) = ec
	goto cr
cn:
	g0 = gZ
	aX = aW
cu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(aX))) = g0
	eH = aX - 8
	g1 = *(*int64)(unsafe.Add(a, uint32(aX-16)))
	if uint64(ed) < uint64(g1) {
		g0 = g1
		aX = eH
		goto cu
	}
	*(*int64)(unsafe.Add(a, uint32(eH))) = ed
	goto co
B:
	if b == e {
		goto a
	}
	if b != e {
		goto cv
	}
cw:
	goto a
cv:
	dl = e - b
	k = dl >> 3
	if k < 2 {
		goto s
	}
	eJ = 1
	dm = k + int32(uint32(dl)>>3)&eJ - eJ
	if 0 < dm {
		goto cx
	}
cy:
	eV = int32(uint32(k-2) >> 1)
	eW = b + eV<<3
	g5 = *(*int64)(unsafe.Add(a, uint32(eW)))
	eX = e - 8
	eg = *(*int64)(unsafe.Add(a, uint32(eX)))
	if uint64(eg) <= uint64(g5) {
		goto s
	}
	dq = eX
	ds = eV
	du = eW
	eh = g5
	eY = dq
	dr = ds
	dt = du
	g6 = eh
cz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(eY))) = g6
	if dr == 0 {
		goto cA
	}
	eZ = 1
	e0 = int32(uint32(dr-eZ) >> (uint(eZ) % 32))
	e1 = b + e0<<3
	g7 = *(*int64)(unsafe.Add(a, uint32(e1)))
	if uint64(g7) < uint64(eg) {
		dq = dt
		ds = e0
		du = e1
		eh = g7
		eY = dq
		dr = ds
		dt = du
		g6 = eh
		goto cz
	}
cA:
	*(*int64)(unsafe.Add(a, uint32(dt))) = eg
s:
	if e != e {
		goto cB
	}
cC:
	if 2 <= k {
		goto cD
	}
cE:
	goto cw
cx:
	eK = 2
	eL = dm - eK
	eM = int32(uint32(eL) >> 1)
	ju = base.I32_div_s(eL, eK)
	l = ju
cF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(dm == 1)|base.B2i32(uint32(eM) < uint32(l)) != 0 {
		goto t
	}
	eN = 1
	eO = l<<(uint(eN)%32) | eN
	dn = 3
	jI = *(*int64)(unsafe.Add(a, uint32(b+eO<<(uint(dn)%32))))
	jJ = *(*int64)(unsafe.Add(a, uint32(b+l<<4+16)))
	eP = eO + base.B2i32(uint64(jI) < uint64(jJ))
	g2 = *(*int64)(unsafe.Add(a, uint32(b+eP<<(uint(dn)%32))))
	ee = *(*int64)(unsafe.Add(a, uint32(b+l<<(uint(dn)%32))))
	if uint64(g2) < uint64(ee) {
		goto t
	}
	do = l
	dp = eP
	ef = g2
	eQ = do
	z = dp
	g3 = ef
cG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(b+eQ<<3))) = g3
	if eM < z {
		goto cH
	}
	eR = 1
	eS = z<<(uint(eR)%32) | eR
	eT = 3
	jK = *(*int64)(unsafe.Add(a, uint32(b+eS<<(uint(eT)%32))))
	jL = *(*int64)(unsafe.Add(a, uint32(b+z<<4+16)))
	eU = eS + base.B2i32(uint64(jK) < uint64(jL))
	g4 = *(*int64)(unsafe.Add(a, uint32(b+eU<<(uint(eT)%32))))
	if uint64(ee) <= uint64(g4) {
		do = z
		dp = eU
		ef = g4
		eQ = do
		z = dp
		g3 = ef
		goto cG
	}
cH:
	*(*int64)(unsafe.Add(a, uint32(b+z<<3))) = ee
t:
	if 0 < l {
		l = l - 1
		goto cF
	}
	goto cy
cB:
	e2 = 2
	aY = e
cI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = *(*int64)(unsafe.Add(a, uint32(aY)))
	g8 = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(g8) <= uint64(aq) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(aY))) = g8
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	if k < e2 {
		goto g
	}
	if base.B2i32(dl == 16) == 0 {
		goto cJ
	}
	dv = 1
cK:
	g9 = *(*int64)(unsafe.Add(a, uint32(b+dv<<3)))
	if uint64(g9) < uint64(aq) {
		goto g
	}
	dw = 0
	dx = dv
	ei = g9
	e4 = dw
	X = dx
	ha = ei
cL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(b+e4<<3))) = ha
	if int32(uint32(k-e2)>>1) < X {
		goto cM
	}
	e5 = 1
	e6 = X << (uint(e5) % 32)
	dy = e6 | e5
	dz = e6 + 2
	if dz < k {
		goto cN
	}
	dA = dy
cO:
	hb = *(*int64)(unsafe.Add(a, uint32(b+dA<<3)))
	if uint64(aq) <= uint64(hb) {
		dw = X
		dx = dA
		ei = hb
		e4 = dw
		X = dx
		ha = ei
		goto cL
	}
cM:
	*(*int64)(unsafe.Add(a, uint32(b+X<<3))) = aq
g:
	e9 = aY + 8
	if e9 != e {
		aY = e9
		goto cI
	}
	goto cC
cJ:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	jN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(jM) < uint64(jN) {
		goto cP
	}
	e3 = 1
cQ:
	dv = e3
	goto cK
cP:
	e3 = 2
	goto cQ
cN:
	e7 = 3
	jO = *(*int64)(unsafe.Add(a, uint32(b+dy<<(uint(e7)%32))))
	jP = *(*int64)(unsafe.Add(a, uint32(b+dz<<(uint(e7)%32))))
	if uint64(jO) < uint64(jP) {
		goto cR
	}
	e8 = dy
cS:
	dA = e8
	goto cO
cR:
	e8 = dz
	goto cS
cD:
	fa = e
	Y = k
cT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)))
	dB = b
	dC = 0
cU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fb = 1
	fc = dC << (uint(fb) % 32)
	fd = fc | fb
	fe = dB + dC<<3
	aZ = fe + 8
	ff = fc + 2
	if Y <= ff {
		goto cV
	}
	ar = *(*int64)(unsafe.Add(a, uint32(aZ)))
	fg = fe + 16
	as = *(*int64)(unsafe.Add(a, uint32(fg)))
	jv = base.B2i32(uint64(ar) < uint64(as))
	if uint64(ar) < uint64(as) {
		goto cW
	}
	fh = fd
cX:
	if uint64(ar) < uint64(as) {
		goto cY
	}
	fi = aZ
cZ:
	if uint64(as) < uint64(ar) {
		goto c0
	}
	hd = as
c1:
	n = fi
	dD = fh
	he = hd
c2:
	*(*int64)(unsafe.Add(a, uint32(dB))) = he
	if dD <= int32(uint32(Y-2)>>1) {
		dB = n
		dC = dD
		goto cU
	}
	a0 = fa - 8
	if a0 == n {
		goto c3
	}
	jR = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(n))) = jR
	*(*int64)(unsafe.Add(a, uint32(a0))) = hc
	fj = (n - b + 8) >> 3
	if fj < 2 {
		goto h
	}
	fk = int32(uint32(fj-2) >> 1)
	fl = b + fk<<3
	hf = *(*int64)(unsafe.Add(a, uint32(fl)))
	ej = *(*int64)(unsafe.Add(a, uint32(n)))
	if uint64(ej) <= uint64(hf) {
		goto h
	}
	dF = fl
	dG = n
	dI = fk
	ek = hf
	dE = dF
	fm = dG
	dH = dI
	hg = ek
c4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(fm))) = hg
	if dH == 0 {
		goto c5
	}
	fn = 1
	fo = int32(uint32(dH-fn) >> (uint(fn) % 32))
	fp = b + fo<<3
	hh = *(*int64)(unsafe.Add(a, uint32(fp)))
	if uint64(hh) < uint64(ej) {
		dF = fp
		dG = dE
		dI = fo
		ek = hh
		dE = dF
		fm = dG
		dH = dI
		hg = ek
		goto c4
	}
c5:
	*(*int64)(unsafe.Add(a, uint32(dE))) = ej
h:
	if 2 < Y {
		fa = a0
		Y = Y - 1
		goto cT
	}
	goto cE
cV:
	jQ = *(*int64)(unsafe.Add(a, uint32(aZ)))
	n = aZ
	dD = fd
	he = jQ
	goto c2
cW:
	fh = ff
	goto cX
cY:
	fi = fg
	goto cZ
c0:
	hd = ar
	goto c1
c3:
	*(*int64)(unsafe.Add(a, uint32(n))) = hc
	goto h
C:
	bG = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(p) < uint64(bG) {
		goto c6
	}
	hi = p
c7:
	*(*int64)(unsafe.Add(a, uint32(j))) = hi
	if uint64(bG) < uint64(p) {
		goto c8
	}
	hj = p
c9:
	*(*int64)(unsafe.Add(a, uint32(g))) = hj
	bH = *(*int64)(unsafe.Add(a, uint32(j)))
	bI = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(bI) < uint64(bH) {
		goto da
	}
	hk = bI
db:
	*(*int64)(unsafe.Add(a, uint32(j))) = hk
	jS = *(*int64)(unsafe.Add(a, uint32(b)))
	bJ = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(bH) < uint64(bI) {
		goto dc
	}
	at = bI
dd:
	jw = base.B2i32(uint64(at) < uint64(bJ))
	if uint64(at) < uint64(bJ) {
		goto de
	}
	hl = bJ
df:
	*(*int64)(unsafe.Add(a, uint32(b))) = hl
	jT = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(at) < uint64(bJ) {
		goto dg
	}
	hm = at
dh:
	*(*int64)(unsafe.Add(a, uint32(g))) = hm
	u = g - 8
	bK = *(*int64)(unsafe.Add(a, uint32(u)))
	bL = *(*int64)(unsafe.Add(a, uint32(aR)))
	if uint64(bL) < uint64(bK) {
		goto di
	}
	hn = bL
dj:
	*(*int64)(unsafe.Add(a, uint32(aR))) = hn
	if uint64(bK) < uint64(bL) {
		goto dk
	}
	ho = bL
dl:
	*(*int64)(unsafe.Add(a, uint32(u))) = ho
	bM = *(*int64)(unsafe.Add(a, uint32(aR)))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(bN) < uint64(bM) {
		goto dm
	}
	hp = bN
dn:
	*(*int64)(unsafe.Add(a, uint32(aR))) = hp
	jU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(u)))
	if uint64(bM) < uint64(bN) {
		goto do
	}
	au = bN
dp:
	jx = base.B2i32(uint64(au) < uint64(bO))
	if uint64(au) < uint64(bO) {
		goto dq
	}
	hq = bO
dr:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hq
	jV = *(*int64)(unsafe.Add(a, uint32(u)))
	if uint64(au) < uint64(bO) {
		goto ds
	}
	hr = au
dt:
	*(*int64)(unsafe.Add(a, uint32(u))) = hr
	bP = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if uint64(bQ) < uint64(bP) {
		goto du
	}
	hs = bQ
dv:
	*(*int64)(unsafe.Add(a, uint32(aQ))) = hs
	if uint64(bP) < uint64(bQ) {
		goto dw
	}
	ht = bQ
dx:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ht
	bR = *(*int64)(unsafe.Add(a, uint32(aQ)))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(bS) < uint64(bR) {
		goto dy
	}
	hu = bS
dz:
	*(*int64)(unsafe.Add(a, uint32(aQ))) = hu
	jW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bT = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if uint64(bR) < uint64(bS) {
		goto dA
	}
	av = bS
dB:
	jy = base.B2i32(uint64(av) < uint64(bT))
	if uint64(av) < uint64(bT) {
		goto dC
	}
	hv = bT
dD:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hv
	bU = *(*int64)(unsafe.Add(a, uint32(g)))
	jX = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if uint64(av) < uint64(bT) {
		goto dE
	}
	aw = av
dF:
	if uint64(aw) < uint64(bU) {
		goto dG
	}
	ax = aw
dH:
	q = *(*int64)(unsafe.Add(a, uint32(u)))
	if uint64(q) < uint64(ax) {
		goto dI
	}
	hw = q
dJ:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hw
	if uint64(bU) < uint64(aw) {
		goto dK
	}
	K = aw
dL:
	jz = base.B2i32(uint64(q) < uint64(K))
	if uint64(q) < uint64(K) {
		goto dM
	}
	hx = K
dN:
	*(*int64)(unsafe.Add(a, uint32(u))) = hx
	if uint64(ax) < uint64(q) {
		goto dO
	}
	hy = q
dP:
	if uint64(q) < uint64(K) {
		goto dQ
	}
	el = hy
dR:
	*(*int64)(unsafe.Add(a, uint32(g))) = el
	jY = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = el
	*(*int64)(unsafe.Add(a, uint32(g))) = jY
	goto P
c6:
	hi = bG
	goto c7
c8:
	hj = bG
	goto c9
da:
	hk = bH
	goto db
dc:
	at = bH
	goto dd
de:
	hl = jS
	goto df
dg:
	hm = jT
	goto dh
di:
	hn = bK
	goto dj
dk:
	ho = bK
	goto dl
dm:
	hp = bM
	goto dn
do:
	au = bM
	goto dp
dq:
	hq = jU
	goto dr
ds:
	hr = jV
	goto dt
du:
	hs = bP
	goto dv
dw:
	ht = bP
	goto dx
dy:
	hu = bR
	goto dz
dA:
	av = bR
	goto dB
dC:
	hv = jW
	goto dD
dE:
	aw = jX
	goto dF
dG:
	ax = bU
	goto dH
dI:
	hw = ax
	goto dJ
dK:
	K = bU
	goto dL
dM:
	hx = q
	goto dN
dO:
	hy = ax
	goto dP
dQ:
	el = K
	goto dR
D:
	hz = bV
	goto E
F:
	hA = bV
	goto G
H:
	hB = bW
	goto I
J:
	ay = bW
	goto K
L:
	hC = jZ
	goto M
N:
	hD = j0
	goto O
i:
	goto Z
Q:
	A = b + 8
dS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(A) {
		v = A
		goto j
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(A)))
	if uint64(j3) <= uint64(r) {
		A = A + 8
		goto dS
	}
	v = A
	goto j
S:
	ft = e
dT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dK = ft - 8
	j5 = *(*int64)(unsafe.Add(a, uint32(dK)))
	if uint64(r) < uint64(j5) {
		ft = dK
		goto dT
	}
	a1 = dK
	goto T
U:
	j6 = *(*int64)(unsafe.Add(a, uint32(a1)))
	j7 = *(*int64)(unsafe.Add(a, uint32(v)))
	dL = a1
	hE = j6
	hF = j7
	dM = v
dU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(dM))) = hE
	*(*int64)(unsafe.Add(a, uint32(dL))) = hF
	fu = dM
dV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = fu + 8
	hG = *(*int64)(unsafe.Add(a, uint32(aa)))
	if uint64(hG) <= uint64(r) {
		fu = aa
		goto dV
	}
	fv = dL
dW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a2 = fv - 8
	hH = *(*int64)(unsafe.Add(a, uint32(a2)))
	if uint64(r) < uint64(hH) {
		fv = a2
		goto dW
	}
	if uint32(aa) < uint32(a2) {
		dL = a2
		hE = hH
		hF = hG
		dM = aa
		goto dU
	}
	dN = aa
	goto V
W:
	j8 = *(*int64)(unsafe.Add(a, uint32(dO)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j8
	goto X
aa:
	B = b + 8
dX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(B) {
		o = B
		goto k
	}
	ka = *(*int64)(unsafe.Add(a, uint32(B)))
	if uint64(ka) <= uint64(f) {
		B = B + 8
		goto dX
	}
	o = B
	goto k
ac:
	fx = e
dY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dQ = fx - 8
	kc = *(*int64)(unsafe.Add(a, uint32(dQ)))
	if uint64(f) < uint64(kc) {
		fx = dQ
		goto dY
	}
	ab = dQ
	goto ad
ae:
	kd = *(*int64)(unsafe.Add(a, uint32(o)))
	ke = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(o))) = ke
	*(*int64)(unsafe.Add(a, uint32(ab))) = kd
	a3 = o + 8
	goto af
ag:
	en = em
	eo = em
	a4 = a3
	a5 = dR
dZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if en == 0 {
		goto d0
	}
	bZ = en
d1:
	if eo == 0 {
		goto d2
	}
	b0 = eo
d3:
	hQ = 0
	if base.B2i32(bZ == hQ)|base.B2i32(b0 == hQ) != 0 {
		x = bZ
		i = b0
		goto u
	}
	b1 = bZ
	b2 = b0
d4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fA = 3
	fB = a4 + base.I32_wrap_i64(base.I64_ctz(b1))<<(uint(fA)%32)
	kn = *(*int64)(unsafe.Add(a, uint32(fB)))
	fC = a5 - base.I32_wrap_i64(base.I64_ctz(b2))<<(uint(fA)%32)
	ko = *(*int64)(unsafe.Add(a, uint32(fC)))
	*(*int64)(unsafe.Add(a, uint32(fB))) = ko
	*(*int64)(unsafe.Add(a, uint32(fC))) = kn
	hR = 1
	b3 = (b1 - hR) & b1
	b4 = (b2 - hR) & b2
	if b4 == 0 {
		x = b3
		i = b4
		goto u
	}
	if b3 != 0 {
		b1 = b3
		b2 = b4
		goto d4
	}
	x = b3
	i = b4
u:
	dS = base.B2i32(i == 0)
	if i == 0 {
		goto d5
	}
	fD = 0
d6:
	ac = a5 + fD
	if x == 0 {
		goto d7
	}
	fE = 0
d8:
	ad = a4 + fE
	fF = ac - ad
	if 1008 < fF {
		en = x
		eo = i
		a4 = ad
		a5 = ac
		goto dZ
	}
	fG = fF >> 3
	if x|i == 0 {
		hS = i
		fJ = ad
		fK = dS
		fL = ac
		fM = fG
		goto ah
	}
	fH = fG - 63
	fI = 64
	if x == 0 {
		hT = i
		a6 = ad
		ae = fH
		fP = dS
		fQ = ac
		fR = fI
		goto ai
	}
	b6 = x
	h4 = i
	dU = ad
	af = fH
	fU = dS
	ag = ac
	fV = fI
	goto an
d0:
	hI = 0
	L = hI
	hJ = hI
	C = a4
d9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kf = *(*int64)(unsafe.Add(a, uint32(C)))
	kg = *(*int64)(unsafe.Add(a, uint32(C+8)))
	kh = *(*int64)(unsafe.Add(a, uint32(C+16)))
	ki = *(*int64)(unsafe.Add(a, uint32(C+24)))
	hK = base.I64_extend_i32_u(base.B2i32(uint64(f) <= uint64(kf)))<<(uint(L)%64) | hJ | base.I64_extend_i32_u(base.B2i32(uint64(f) <= uint64(kg)))<<(uint(L+1)%64) | base.I64_extend_i32_u(base.B2i32(uint64(f) <= uint64(kh)))<<(uint(L+2)%64) | base.I64_extend_i32_u(base.B2i32(uint64(f) <= uint64(ki)))<<(uint(L+3)%64)
	hL = L + 4
	if hL != 64 {
		L = hL
		hJ = hK
		C = C + 32
		goto d9
	}
	bZ = hK
	goto d1
d2:
	hM = 0
	N = hM
	hN = hM
	D = a5
ea:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kj = *(*int64)(unsafe.Add(a, uint32(D)))
	kk = *(*int64)(unsafe.Add(a, uint32(D-8)))
	kl = *(*int64)(unsafe.Add(a, uint32(D-16)))
	km = *(*int64)(unsafe.Add(a, uint32(D-24)))
	hO = base.I64_extend_i32_u(base.B2i32(uint64(kj) < uint64(f)))<<(uint(N)%64) | hN | base.I64_extend_i32_u(base.B2i32(uint64(kk) < uint64(f)))<<(uint(N+1)%64) | base.I64_extend_i32_u(base.B2i32(uint64(kl) < uint64(f)))<<(uint(N+2)%64) | base.I64_extend_i32_u(base.B2i32(uint64(km) < uint64(f)))<<(uint(N+3)%64)
	hP = N + 4
	if hP != 64 {
		N = hP
		hN = hO
		D = D - 32
		goto ea
	}
	b0 = hO
	goto d3
d5:
	fD = -512
	goto d6
d7:
	fE = 512
	goto d8
aj:
	es = 0
	goto l
ak:
	O = b5
	hW = b5
	E = a6
eb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kp = *(*int64)(unsafe.Add(a, uint32(E)))
	kq = *(*int64)(unsafe.Add(a, uint32(E+8)))
	kr = *(*int64)(unsafe.Add(a, uint32(E+16)))
	ks = *(*int64)(unsafe.Add(a, uint32(E+24)))
	ep = base.I64_extend_i32_u(base.B2i32(uint64(f) <= uint64(kp)))<<(uint(O)%64) | hW | base.I64_extend_i32_u(base.B2i32(uint64(f) <= uint64(kq)))<<(uint(O+1)%64) | base.I64_extend_i32_u(base.B2i32(uint64(f) <= uint64(kr)))<<(uint(O+2)%64) | base.I64_extend_i32_u(base.B2i32(uint64(f) <= uint64(ks)))<<(uint(O+3)%64)
	fS = E + 32
	eq = O + 4
	if eq != hU&2147483644 {
		O = eq
		hW = ep
		E = fS
		goto eb
	}
	if hV == 0 {
		es = ep
		goto l
	}
	hX = eq
	hY = ep
	fT = fS
	goto al
ao:
	P = b7
	h7 = b7
	F = ag
ec:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ku = *(*int64)(unsafe.Add(a, uint32(F)))
	kv = *(*int64)(unsafe.Add(a, uint32(F-8)))
	kw = *(*int64)(unsafe.Add(a, uint32(F-16)))
	kx = *(*int64)(unsafe.Add(a, uint32(F-24)))
	et = base.I64_extend_i32_u(base.B2i32(uint64(ku) < uint64(f)))<<(uint(P)%64) | h7 | base.I64_extend_i32_u(base.B2i32(uint64(kv) < uint64(f)))<<(uint(P+1)%64) | base.I64_extend_i32_u(base.B2i32(uint64(kw) < uint64(f)))<<(uint(P+2)%64) | base.I64_extend_i32_u(base.B2i32(uint64(kx) < uint64(f)))<<(uint(P+3)%64)
	fX = F - 32
	eu = P + 4
	if eu != h5&2147483644 {
		P = eu
		h7 = et
		F = fX
		goto ec
	}
	if h6 == 0 {
		az = et
		goto m
	}
	h8 = eu
	h9 = et
	fY = fX
	goto ap
as:
	f2 = af
	goto at
au:
	f4 = fV
	goto av
aw:
	ew = aA
	ah = f3
ed:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ii = -1
	f5 = base.I32_wrap_i64(base.I64_clz(ew)) ^ 63
	ij = ew & (ii<<(uint(base.I64_extend_i32_u(f5))%64) ^ ii)
	dX = dW + f5<<3
	if dX != ah {
		goto ee
	}
ef:
	f6 = ah - 8
	if base.B2i32(ij == 0) == 0 {
		ew = ij
		ah = f6
		goto ed
	}
	dZ = f6 + 8
	goto o
ee:
	kB = *(*int64)(unsafe.Add(a, uint32(dX)))
	kC = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(dX))) = kC
	*(*int64)(unsafe.Add(a, uint32(ah))) = kB
	goto ef
ay:
	kD = *(*int64)(unsafe.Add(a, uint32(dY)))
	kE = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(dY))) = kE
	*(*int64)(unsafe.Add(a, uint32(ai))) = kD
	goto az
aA:
	kF = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kF
	goto aB
p:
	m.StepsLeft = c - 1
	Fn603(m, b, h, Z, fr)
	a = m.M
	c = m.StepsLeft
	aN = h + 8
	aO = Z
	aP = 0
	goto f
d:
	w = 1
	goto b
aF:
	cq = *(*int64)(unsafe.Add(a, uint32(b)))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(cr) < uint64(cq) {
		goto eg
	}
	iC = cr
eh:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iC
	if uint64(cq) < uint64(cr) {
		goto ei
	}
	iD = cr
ej:
	*(*int64)(unsafe.Add(a, uint32(b))) = iD
	G = h - 8
	cs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ct = *(*int64)(unsafe.Add(a, uint32(G)))
	if uint64(ct) < uint64(cs) {
		goto ek
	}
	iE = ct
el:
	*(*int64)(unsafe.Add(a, uint32(G))) = iE
	if uint64(cs) < uint64(ct) {
		goto em
	}
	iF = ct
en:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iF
	cu = *(*int64)(unsafe.Add(a, uint32(G)))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(cv) < uint64(cu) {
		goto eo
	}
	iG = cv
ep:
	*(*int64)(unsafe.Add(a, uint32(G))) = iG
	if uint64(cu) < uint64(cv) {
		goto eq
	}
	cw = cv
er:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(cx) < uint64(cw) {
		goto es
	}
	iH = cx
et:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iH
	kH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(cw) < uint64(cx) {
		goto eu
	}
	iI = cx
ev:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iI
	cy = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(G)))
	if uint64(cz) < uint64(cy) {
		goto ew
	}
	iJ = cz
ex:
	*(*int64)(unsafe.Add(a, uint32(G))) = iJ
	cA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(aD) < uint64(cA) {
		goto ey
	}
	aE = aD
ez:
	if uint64(cy) < uint64(cz) {
		goto eA
	}
	R = cz
eB:
	if uint64(R) < uint64(aE) {
		goto eC
	}
	iK = R
eD:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iK
	cB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(cA) < uint64(aD) {
		goto eE
	}
	cC = aD
eF:
	if uint64(cC) < uint64(cB) {
		goto eG
	}
	iL = cB
eH:
	*(*int64)(unsafe.Add(a, uint32(b))) = iL
	if uint64(aE) < uint64(R) {
		goto eI
	}
	cD = R
eJ:
	if uint64(cB) < uint64(cC) {
		goto eK
	}
	aF = cB
eL:
	if uint64(aF) < uint64(cD) {
		goto eM
	}
	iM = aF
eN:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iM
	if uint64(cD) < uint64(aF) {
		goto eO
	}
	iN = aF
eP:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iN
	w = 1
	goto b
aE:
	ci = *(*int64)(unsafe.Add(a, uint32(b)))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(cj) < uint64(ci) {
		goto eQ
	}
	iu = cj
eR:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iu
	if uint64(ci) < uint64(cj) {
		goto eS
	}
	iv = cj
eT:
	*(*int64)(unsafe.Add(a, uint32(b))) = iv
	a9 = h - 8
	ck = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(a9)))
	if uint64(cl) < uint64(ck) {
		goto eU
	}
	iw = cl
eV:
	*(*int64)(unsafe.Add(a, uint32(a9))) = iw
	cm = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(ck) < uint64(cl) {
		goto eW
	}
	aB = cl
eX:
	if uint64(aB) < uint64(cm) {
		goto eY
	}
	ix = aB
eZ:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ix
	if uint64(cm) < uint64(aB) {
		goto e0
	}
	iy = aB
e1:
	*(*int64)(unsafe.Add(a, uint32(b))) = iy
	cn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	co = *(*int64)(unsafe.Add(a, uint32(a9)))
	if uint64(co) < uint64(cn) {
		goto e2
	}
	iz = co
e3:
	*(*int64)(unsafe.Add(a, uint32(a9))) = iz
	cp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(cn) < uint64(co) {
		goto e4
	}
	aC = co
e5:
	if uint64(aC) < uint64(cp) {
		goto e6
	}
	iA = aC
e7:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iA
	if uint64(cp) < uint64(aC) {
		goto e8
	}
	iB = aC
e9:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iB
	w = 1
	goto b
aD:
	a8 = h - 8
	cc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(a8)))
	if uint64(cd) < uint64(cc) {
		goto fa
	}
	ip = cd
fb:
	*(*int64)(unsafe.Add(a, uint32(a8))) = ip
	if uint64(cc) < uint64(cd) {
		goto fc
	}
	iq = cd
fd:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iq
	ce = *(*int64)(unsafe.Add(a, uint32(a8)))
	cf = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(cf) < uint64(ce) {
		goto fe
	}
	ir = cf
ff:
	*(*int64)(unsafe.Add(a, uint32(a8))) = ir
	if uint64(ce) < uint64(cf) {
		goto fg
	}
	cg = cf
fh:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ch) < uint64(cg) {
		goto fi
	}
	is = ch
fj:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = is
	kG = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(cg) < uint64(ch) {
		goto fk
	}
	it = ch
fl:
	*(*int64)(unsafe.Add(a, uint32(b))) = it
	w = 1
	goto b
aC:
	f9 = h - 8
	in = *(*int64)(unsafe.Add(a, uint32(f9)))
	io = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(io) <= uint64(in) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = in
	*(*int64)(unsafe.Add(a, uint32(f9))) = io
	w = 1
	goto b
fa:
	ip = cc
	goto fb
fc:
	iq = cc
	goto fd
fe:
	ir = ce
	goto ff
fg:
	cg = ce
	goto fh
fi:
	is = cg
	goto fj
fk:
	it = kG
	goto fl
eQ:
	iu = ci
	goto eR
eS:
	iv = ci
	goto eT
eU:
	iw = ck
	goto eV
eW:
	aB = ck
	goto eX
eY:
	ix = cm
	goto eZ
e0:
	iy = cm
	goto e1
e2:
	iz = cn
	goto e3
e4:
	aC = cn
	goto e5
e6:
	iA = cp
	goto e7
e8:
	iB = cp
	goto e9
eg:
	iC = cq
	goto eh
ei:
	iD = cq
	goto ej
ek:
	iE = cs
	goto el
em:
	iF = cs
	goto en
eo:
	iG = cu
	goto ep
eq:
	cw = cu
	goto er
es:
	iH = cw
	goto et
eu:
	iI = kH
	goto ev
ew:
	iJ = cy
	goto ex
ey:
	aE = cA
	goto ez
eA:
	R = cy
	goto eB
eC:
	iK = aE
	goto eD
eE:
	cC = cA
	goto eF
eG:
	iL = aD
	goto eH
eI:
	cD = aE
	goto eJ
eK:
	aF = cC
	goto eL
eM:
	iM = cD
	goto eN
eO:
	iN = R
	goto eP
aG:
	aG = cE
	goto aH
aI:
	iO = aG
	goto aJ
aK:
	S = cE
	goto aL
aM:
	iP = s
	goto aN
aO:
	iQ = aG
	goto aP
aQ:
	iR = S
	goto aR
q:
	gi = 8
	gj = aj + gi
	if gj != h {
		d0 = aj
		d1 = gj
		d3 = d2 + gi
		d5 = gh
		gc = d0
		aj = d1
		d2 = d3
		d4 = d5
		goto aS
	}
	goto d
e:
	I = 1
	goto c
aY:
	cU = *(*int64)(unsafe.Add(a, uint32(d)))
	cV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(cV) < uint64(cU) {
		goto fm
	}
	ja = cV
fn:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ja
	if uint64(cU) < uint64(cV) {
		goto fo
	}
	jb = cV
fp:
	*(*int64)(unsafe.Add(a, uint32(d))) = jb
	H = e - 8
	cW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	cX = *(*int64)(unsafe.Add(a, uint32(H)))
	if uint64(cX) < uint64(cW) {
		goto fq
	}
	jc = cX
fr:
	*(*int64)(unsafe.Add(a, uint32(H))) = jc
	if uint64(cW) < uint64(cX) {
		goto fs
	}
	jd = cX
ft:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = jd
	cY = *(*int64)(unsafe.Add(a, uint32(H)))
	cZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if uint64(cZ) < uint64(cY) {
		goto fu
	}
	je = cZ
fv:
	*(*int64)(unsafe.Add(a, uint32(H))) = je
	if uint64(cY) < uint64(cZ) {
		goto fw
	}
	c0 = cZ
fx:
	c1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if uint64(c1) < uint64(c0) {
		goto fy
	}
	jf = c1
fz:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = jf
	kJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if uint64(c0) < uint64(c1) {
		goto fA
	}
	jg = c1
fB:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = jg
	c2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	c3 = *(*int64)(unsafe.Add(a, uint32(H)))
	if uint64(c3) < uint64(c2) {
		goto fC
	}
	jh = c3
fD:
	*(*int64)(unsafe.Add(a, uint32(H))) = jh
	c4 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(aJ) < uint64(c4) {
		goto fE
	}
	aK = aJ
fF:
	if uint64(c2) < uint64(c3) {
		goto fG
	}
	T = c3
fH:
	if uint64(T) < uint64(aK) {
		goto fI
	}
	ji = T
fJ:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ji
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if uint64(c4) < uint64(aJ) {
		goto fK
	}
	c6 = aJ
fL:
	if uint64(c6) < uint64(c5) {
		goto fM
	}
	jj = c5
fN:
	*(*int64)(unsafe.Add(a, uint32(d))) = jj
	if uint64(aK) < uint64(T) {
		goto fO
	}
	c7 = T
fP:
	if uint64(c5) < uint64(c6) {
		goto fQ
	}
	aL = c5
fR:
	if uint64(aL) < uint64(c7) {
		goto fS
	}
	jk = aL
fT:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = jk
	if uint64(c7) < uint64(aL) {
		goto fU
	}
	jl = aL
fV:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = jl
	I = 1
	goto c
aX:
	cM = *(*int64)(unsafe.Add(a, uint32(d)))
	cN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if uint64(cN) < uint64(cM) {
		goto fW
	}
	i2 = cN
fX:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i2
	if uint64(cM) < uint64(cN) {
		goto fY
	}
	i3 = cN
fZ:
	*(*int64)(unsafe.Add(a, uint32(d))) = i3
	bc = e - 8
	cO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(bc)))
	if uint64(cP) < uint64(cO) {
		goto f0
	}
	i4 = cP
f1:
	*(*int64)(unsafe.Add(a, uint32(bc))) = i4
	cQ = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(cO) < uint64(cP) {
		goto f2
	}
	aH = cP
f3:
	if uint64(aH) < uint64(cQ) {
		goto f4
	}
	i5 = aH
f5:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i5
	if uint64(cQ) < uint64(aH) {
		goto f6
	}
	i6 = aH
f7:
	*(*int64)(unsafe.Add(a, uint32(d))) = i6
	cR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	cS = *(*int64)(unsafe.Add(a, uint32(bc)))
	if uint64(cS) < uint64(cR) {
		goto f8
	}
	i7 = cS
f9:
	*(*int64)(unsafe.Add(a, uint32(bc))) = i7
	cT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(cR) < uint64(cS) {
		goto ga
	}
	aI = cS
gb:
	if uint64(aI) < uint64(cT) {
		goto gc
	}
	i8 = aI
gd:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i8
	if uint64(cT) < uint64(aI) {
		goto ge
	}
	i9 = aI
gf:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i9
	I = 1
	goto c
aW:
	bb = e - 8
	cG = *(*int64)(unsafe.Add(a, uint32(d)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(bb)))
	if uint64(cH) < uint64(cG) {
		goto gg
	}
	iX = cH
gh:
	*(*int64)(unsafe.Add(a, uint32(bb))) = iX
	if uint64(cG) < uint64(cH) {
		goto gi
	}
	iY = cH
gj:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = iY
	cI = *(*int64)(unsafe.Add(a, uint32(bb)))
	cJ = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(cJ) < uint64(cI) {
		goto gk
	}
	iZ = cJ
gl:
	*(*int64)(unsafe.Add(a, uint32(bb))) = iZ
	if uint64(cI) < uint64(cJ) {
		goto gm
	}
	cK = cJ
gn:
	cL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(cL) < uint64(cK) {
		goto gp
	}
	i0 = cL
gq:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i0
	kI = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(cK) < uint64(cL) {
		goto gr
	}
	i1 = cL
gs:
	*(*int64)(unsafe.Add(a, uint32(d))) = i1
	I = 1
	goto c
aV:
	gk = e - 8
	iV = *(*int64)(unsafe.Add(a, uint32(gk)))
	iW = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(iW) <= uint64(iV) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = iV
	*(*int64)(unsafe.Add(a, uint32(gk))) = iW
	I = 1
	goto c
gg:
	iX = cG
	goto gh
gi:
	iY = cG
	goto gj
gk:
	iZ = cI
	goto gl
gm:
	cK = cI
	goto gn
gp:
	i0 = cK
	goto gq
gr:
	i1 = kI
	goto gs
fW:
	i2 = cM
	goto fX
fY:
	i3 = cM
	goto fZ
f0:
	i4 = cO
	goto f1
f2:
	aH = cO
	goto f3
f4:
	i5 = cQ
	goto f5
f6:
	i6 = cQ
	goto f7
f8:
	i7 = cR
	goto f9
ga:
	aI = cR
	goto gb
gc:
	i8 = cT
	goto gd
ge:
	i9 = cT
	goto gf
fm:
	ja = cU
	goto fn
fo:
	jb = cU
	goto fp
fq:
	jc = cW
	goto fr
fs:
	jd = cW
	goto ft
fu:
	je = cY
	goto fv
fw:
	c0 = cY
	goto fx
fy:
	jf = c0
	goto fz
fA:
	jg = kJ
	goto fB
fC:
	jh = c2
	goto fD
fE:
	aK = c4
	goto fF
fG:
	T = c2
	goto fH
fI:
	ji = aK
	goto fJ
fK:
	c6 = c4
	goto fL
fM:
	jj = aJ
	goto fN
fO:
	c7 = aK
	goto fP
fQ:
	aL = c6
	goto fR
fS:
	jk = c7
	goto fT
fU:
	jl = T
	goto fV
aZ:
	aM = c8
	goto a0
a1:
	jm = aM
	goto a2
a3:
	U = c8
	goto a4
a5:
	jn = t
	goto a6
a7:
	jo = aM
	goto a8
a9:
	jp = U
	goto ba
r:
	gt = 8
	gu = ak + gt
	if gu != e {
		d6 = ak
		d7 = gu
		d9 = d8 + gt
		eb = gs
		gm = d6
		ak = d7
		d8 = d9
		ea = eb
		goto bb
	}
	goto e
be:
	if w == 0 {
		aN = b
		e = h
		aO = Z
		aP = W
		goto f
	}
	goto a
	goto a
}
func Fn2095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d2, b, d3, ba, bb, E, F, d4, f, bc, d5, bd, d6, d7, d8 int32
	var be, d9, ea, bf, bg, eb, u, ec, r, as, bh, bi, ed, o, bj, v int32
	var w, bk, bl, bm, ee, ef, bn, at, eg, eh, ei, bo, bp, bq, br, ej int32
	var bs, ek, el, em, V, en, eo, ep, bt, bu, au, bv, bw, bx, eq, er int32
	var s, av, by, bz, es, p, bA, x, y, bB, bC, bD, et, eu, bE, aw int32
	var ev, ew, ex, bF, bG, bH, bI, ey, bJ, ez, eA, eB, W, eC, eD, eE int32
	var bK, bL, ax, bM, bN, bO, bP, eF, h, eG, z, bQ, bR, bS, eH, eI int32
	var q, eJ, bT, eK, eL, ay, bU, eM, eN, bV, eO, eP, az, bW, bX, eQ int32
	var eR, bY, eS, X, eT, bZ, b0, Y, b1, b2, Z, aA, aB, L, G, l int32
	var b3, b4, b5, aC, b6, aa, ab, aD, aE, aF, A, eU, eV, eW, eX, eY int32
	var eZ, b7, b8, e0, e1, e2, e3, b9, ca, e4, e5, e6, e7, e8, cb, cc int32
	var e9, fa, fb, fc, fd, fe, N, cd, ce, ff, fg, j, cf, aG, ac, O int32
	var fh, fi, fj, cg, fk, fl, ad, fm, ae, fn, fo, fp, fq, aH, fr, fs int32
	var ch, ci, ft, af, aI, aJ, fu, fv, cj, aK, ck, cl, fw, cm, cn, H int32
	var co, fx, fy, fz, aL, fA, cp, fB, fC, fD, fE, fF, fG, fH, fI, cq int32
	var fJ, cr, cs, fK, fL, fM, ct, fN, fO, cu, aM, cv, cw, cx, fP, ag int32
	var fQ, fR, aN, cy, P, fS, fT, aO, fU, fV, fW, fX, aP, fY, fZ, cz int32
	var cA, f0, f1, f2, cB, cC, cD, f3, f4, f5, cE, aQ, aR, f6, aS, f7 int32
	var B, cF, cG, C, cH, f8, cI, cJ, f9, cK, ah, ga, gb, gc, gd, ge int32
	var gf, gg, cL, cM, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, aT, gs int32
	var gt, cN, gu, gv, gw, g, gx, aU, gy, gz, cO, cP, gA, gB, gC, gD int32
	var gE, cQ, cR, cS, cT, gF, gG, gH, Q, aV, aW, gI, gJ, aX, gK, gL int32
	var gM, gN, gO, gP, gQ, gR, aY, R, gS, gT, aZ, gU, gV, gW, gX, a0 int32
	var gY, gZ, cU, cV, g0, g1, g2, cW, cX, cY, g3, g4, g5, g6, cZ, c0 int32
	var g7, c1, t, c2, g8, c3, g9, ha, hb, hc, hd, he, i, a1, hf, c4 int32
	var hg, c5, c6, hh, hi, c7, c8, hj, hk, D, n, c9, hl, hm, da, hn int32
	var S, ho, hp, db, hq, hr, hs, ht, dc, a2, a3, dd, hu, hv, hw, hx int32
	var hy, hz, hA, ai, a4, I, J, a5, hB, de, hC, df, dg, dh, di, aj int32
	var ak, dj, dk, dl, dm, d, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, al, hV, dn, hW, do, a6, dp, hX int32
	var dq, hY, e, dr, hZ, h0, ds, dt, h1, h2, h3, h4, h5, du, dv, dw int32
	var h6, am, h7, h8, h9, ia, dx, T, ib, ic, id, ie, ig, ih, ii, ij int32
	var an, dy, dz, dA, dB, ik, il, ao, dC, dD, dE, dF, im, in, dG, dH int32
	var dI, dJ, dK, K, dL, dM, io, ip, dN int32
	var iq, ap, ir, is, it, aq, ar, iu, U, dO, dP, iv, dQ, iw, ix, a7 int64
	var dR, dS, dT, iy, iz, iA, a8, iB, iC, dU, iD, dV, dW, iE, iF, iG int64
	var a9, dX, dY, dZ, iH, iI, d0, iJ, d1 int64
	k = 0
	d2 = m.G0
	b = d2 - 416
	m.G0 = b
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ba = b + 124
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25358704
	bb = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	E = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	F = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 356
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bb
	bc = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 240518168576
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+403)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = b + 328
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d5
	m.StepsLeft = c - 1
	d6 = Fn6680(m, bd, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bc
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	be = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if be != 0 {
		goto P
	}
Q:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	if d6 != 0 {
		goto R
	}
	K = b
	dL = k
	dM = E
S:
	*(*int32)(unsafe.Add(a, uint32(K)+120)) = 25358724
	io = *(*int32)(unsafe.Add(a, uint32(K)+124))
	ip = *(*int32)(unsafe.Add(a, uint32(K)+128))
	*(*int32)(unsafe.Add(a, uint32(io))) = ip
	dN = *(*int32)(unsafe.Add(a, uint32(K)+136))
	if dM != dN {
		goto T
	}
U:
	m.G0 = K + 416
	m.StepsLeft = c
	return dL
P:
	m.StepsLeft = c - 1
	Fn1062(m, be)
	a = m.M
	c = m.StepsLeft
	goto Q
R:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bf
	bg = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(bg)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	eb = 25516024
	u = b + 328
	ec = m.G0
	r = ec - 16
	m.G0 = r
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bh == bg {
		goto V
	}
	o = bh
W:
	switch o {
	case 0, 9, 10, 11:
		goto X
	case 1:
		goto Y
	case 2, 3, 4:
		v = 0
		w = o
		goto b
	case 5, 6, 7:
		goto Z
	default:
	case 13, 14, 15:
		goto aa
	case 17, 18, 19:
		goto ab
	case 21, 22, 23:
		goto ac
	case 25, 26, 27:
		bj = o
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	if au != 0 {
		goto ae
	}
	dG = b
	dH = bv
	dI = f
	dJ = k
	dK = E
af:
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH
	K = dG
	dL = dJ
	dM = dK
	goto S
b:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[12]))
	if bl == bk {
		at = bk
		goto v
	}
	bm = 0
	ee = *(*int32)(unsafe.Add(a, uint32(bl)+24))
	if ee == bm {
		at = bm
		goto v
	}
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if ef&128 != 0 {
		goto ag
	}
	bn = 1
ah:
	at = bn
v:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eh = *(*int32)(unsafe.Add(a, _consts[14]))
	ei = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = c - 1
	bo = Fn5881(m, l0, eb, eg, eh, v, ei)
	a = m.M
	c = m.StepsLeft
	bp = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bo
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bq
	if bo != 0 {
		goto ai
	}
	bt = bq
	bu = bp
	au = bf
aj:
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt
	m.G0 = r + 16
	goto ad
Z:
	v = 2
	w = o
	goto b
u:
	v = 16
	w = bj
	goto b
V:
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if 16 < uint32(bi) {
		bj = 25
		goto u
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[16]))))
	o = ed
	goto W
ac:
	v = 12
	w = o
	goto b
ab:
	v = 8
	w = o
	goto b
Y:
	v = 7
	w = o
	goto b
aa:
	v = 6
	w = o
	goto b
X:
	v = 4
	w = o
	goto b
ag:
	bn = 2
	goto ah
ai:
	br = 1
	ej = *(*int32)(unsafe.Add(a, uint32(u)))
	if ej != 0 {
		V = br
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, _consts[12]))
	if bs == 0 {
		goto w
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bs)+24))
	if ek == 0 {
		goto w
	}
	el = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if el&16 == 0 {
		V = br
		goto n
	}
w:
	if as == 0 {
		goto ak
	}
	em = *(*int32)(unsafe.Add(a, uint32(as)+4))
	V = em & 1
n:
	m.StepsLeft = c - 1
	en = Fn1633(m, l0, (w+at)&255, V, r+12, as)
	a = m.M
	c = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bt = ep
	bu = eo
	au = en
	goto aj
ak:
	V = 0
	goto n
ae:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bw
	bx = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(bx)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	eq = 25516024
	er = m.G0
	s = er - 16
	m.G0 = s
	av = *(*int32)(unsafe.Add(a, uint32(u)+12))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if by == bx {
		goto al
	}
	p = by
am:
	switch p {
	case 0, 9, 10, 11:
		goto an
	case 1:
		goto ao
	case 2, 3, 4:
		x = 0
		y = p
		goto c
	case 5, 6, 7:
		goto ap
	default:
	case 13, 14, 15:
		goto aq
	case 17, 18, 19:
		goto ar
	case 21, 22, 23:
		goto as
	case 25, 26, 27:
		bA = p
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bM
	if ax != 0 {
		goto au
	}
	ao = b
	dC = bM
	dD = f
	dE = k
	dF = E
av:
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC
	im = *(*int32)(unsafe.Add(a, uint32(ao)+108))
	in = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	dG = ao
	dH = in
	dI = im
	dJ = dE
	dK = dF
	goto af
c:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[12]))
	if bC == bB {
		aw = bB
		goto y
	}
	bD = 0
	et = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	if et == bD {
		aw = bD
		goto y
	}
	eu = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if eu&128 != 0 {
		goto aw
	}
	bE = 1
ax:
	aw = bE
y:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ew = *(*int32)(unsafe.Add(a, _consts[14]))
	ex = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = c - 1
	bF = Fn5881(m, l0, eq, ev, ew, x, ex)
	a = m.M
	c = m.StepsLeft
	bG = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bF
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bH
	if bF != 0 {
		goto ay
	}
	bK = bH
	bL = bG
	ax = bw
az:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK
	m.G0 = s + 16
	goto at
ap:
	x = 2
	y = p
	goto c
x:
	x = 16
	y = bA
	goto c
al:
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if 16 < uint32(bz) {
		bA = 25
		goto x
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[16]))))
	p = es
	goto am
as:
	x = 12
	y = p
	goto c
ar:
	x = 8
	y = p
	goto c
ao:
	x = 7
	y = p
	goto c
aq:
	x = 6
	y = p
	goto c
an:
	x = 4
	y = p
	goto c
aw:
	bE = 2
	goto ax
ay:
	bI = 1
	ey = *(*int32)(unsafe.Add(a, uint32(u)))
	if ey != 0 {
		W = bI
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[12]))
	if bJ == 0 {
		goto z
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	if ez == 0 {
		goto z
	}
	eA = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if eA&16 == 0 {
		W = bI
		goto o
	}
z:
	if av == 0 {
		goto aA
	}
	eB = *(*int32)(unsafe.Add(a, uint32(av)+4))
	W = eB & 1
o:
	m.StepsLeft = c - 1
	eC = Fn1633(m, l0, (y+aw)&255, W, s+12, av)
	a = m.M
	c = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bK = eE
	bL = eD
	ax = eC
	goto az
aA:
	W = 0
	goto o
au:
	bN = b + 116
	bO = b + 104
	bP = l3 + 4
	eF = m.G0
	h = eF - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	eG = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(eG)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	m.StepsLeft = c - 1
	z = Fn6851(m, l0, 25377616, 8637760, h)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto aB
	}
aC:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = b + 84
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	if z != 0 {
		goto aD
	}
	an = b
	dy = bQ
	dz = f
	dA = k
	dB = E
aE:
	*(*int32)(unsafe.Add(a, uint32(dz))) = dy
	ik = *(*int32)(unsafe.Add(a, uint32(an)+96))
	il = *(*int32)(unsafe.Add(a, uint32(an)+100))
	ao = an
	dC = il
	dD = ik
	dE = dA
	dF = dB
	goto av
aB:
	iq = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	ap = -498216206336
	*(*int64)(unsafe.Add(a, uint32(h))) = iq | ap
	m.StepsLeft = c - 1
	Fn1206(m, z, 0, h)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(z+24))) = -541165879295
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(bO))))
	*(*int64)(unsafe.Add(a, uint32(h))) = ir | ap
	m.StepsLeft = c - 1
	Fn1206(m, z, 2, h)
	a = m.M
	c = m.StepsLeft
	is = int64(*(*uint32)(unsafe.Add(a, uint32(bP))))
	*(*int64)(unsafe.Add(a, uint32(h))) = is | ap
	m.StepsLeft = c - 1
	Fn1206(m, z, 3, h)
	a = m.M
	c = m.StepsLeft
	it = int64(*(*uint32)(unsafe.Add(a, uint32(bN))))
	*(*int64)(unsafe.Add(a, uint32(h))) = it | ap
	m.StepsLeft = c - 1
	Fn1206(m, z, 4, h)
	a = m.M
	c = m.StepsLeft
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	bS = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25377396
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eI
	q = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eJ
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eK = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+56)))
	ay = *(*int32)(unsafe.Add(a, uint32(eL)+512))
	if ay != 0 {
		goto aF
	}
	bU = bT + 72
	m.StepsLeft = c - 1
	eM = Fn6632(m, l0, bU, 64, 1)
	a = m.M
	c = m.StepsLeft
	if eM == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = f
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bV
	eO = *(*int32)(unsafe.Add(a, uint32(bU)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+56)))
	az = *(*int32)(unsafe.Add(a, uint32(eP)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = az
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 316
	if az == 0 {
		dx = bV
		goto A
	}
	bW = az
aH:
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bW == bX {
		goto aI
	}
	bY = 0
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = q
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(bX) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	ar = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b + 280
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = f
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 316
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 216
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 236
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 184
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 25380696
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eT
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bZ == X {
		goto aK
	}
	b0 = b + 40
	Y = b + 80
	b1 = b + 348
	b2 = b + 376
	Z = b + 336
	aA = b + 192
	aB = b + 212
	L = b + 224
	G = b + 244
	l = b + 256
	b3 = b + 272
	b4 = b + 288
	b5 = bZ
	aC = 0
	b6 = bY
	aa = k
	ab = k
	aD = k
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aE = b5
	aF = aC << 2
	A = aC + 1
aM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aE) <= uint32(A-1) {
		goto aN
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+aF)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(l1)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	b7 = *(*int32)(unsafe.Add(a, uint32(eZ)+20))
	if b7 != 0 {
		goto aO
	}
aP:
	m.StepsLeft = c - 1
	e0 = Fn7007(m, l0, l1, Y, b0)
	a = m.M
	c = m.StepsLeft
	if e0 != 0 {
		goto B
	}
	d = 0
a:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(b)+216))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(b)+264))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(b)+280))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+316))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hU
	al = 0
	if d == al {
		T = al
		goto j
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dn = hV + 24
	hW = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = hW - 1
	*(*int64)(unsafe.Add(a, uint32(dn))) = base.I64_extend_i32_u(do) | -541165879296
	if do == 0 {
		goto aQ
	}
aR:
	T = 1
j:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ib))) = ic
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25377396
	id = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(id))) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+88))
	an = b
	dy = ij
	dz = ii
	dA = T
	dB = E
	goto aE
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = dx
	T = 0
	goto j
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ay
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 316
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bR
	bW = ay
	goto aH
aG:
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	dx = eN
	goto A
aI:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+1080)))
	bY = base.B2i32(eR == 0)
	goto aJ
aK:
	d = 1
	goto a
aS:
	dm = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, dl, dm, 1)
	a = m.M
	c = m.StepsLeft
	d = dm
	goto a
p:
	f6 = 8637704
	aS = 0
	f7 = m.G0
	B = f7 - 16
	m.G0 = B
	cF = 1
	cG = 8637760
	m.StepsLeft = c - 1
	C = Fn6769(m, l0, 1029, cF, aS, cG, 25380944, cG, cF, aS)
	a = m.M
	c = m.StepsLeft
	if C == aS {
		goto C
	}
	iz = int64(*(*uint32)(unsafe.Add(a, _consts[17])))
	if iz<<32 == -498216206336 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(aD) | -541165879296
	cH = B + 8
	m.StepsLeft = c - 1
	Fn1121(m, C, 4, cH)
	a = m.M
	c = m.StepsLeft
	iA = int64(*(*uint32)(unsafe.Add(a, uint32(b+92))))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = iA | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, C, 5, cH)
	a = m.M
	c = m.StepsLeft
C:
	m.G0 = B + 16
	if C == 0 {
		goto aU
	}
	a8 = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = base.I64_extend_i32_u(C) | a8
	iB = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iB | a8
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cI = f8 + 24
	iC = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(cI))) = (iC+1)&4294967295 | -541165879296
	dU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	if dU&-4294967296 == a8 {
		goto aV
	}
	iD = *(*int64)(unsafe.Add(a, uint32(l)))
	if iD&-17179869184 == -532575944704 {
		goto aW
	}
	m.StepsLeft = c - 1
	f9 = Fn6871(m, l0, l)
	a = m.M
	c = m.StepsLeft
	cK = f9
aX:
	ah = cK
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ah
	if ah == 0 {
		goto aZ
	}
	if aQ != 0 {
		goto a0
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 0
a1:
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	gK = *(*int32)(unsafe.Add(a, uint32(aX)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if gM != 25380976 {
		goto D
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	if gN&8 == 0 {
		goto a2
	}
D:
	m.StepsLeft = c - 1
	gO = Fn1967(m, l0, aB, aA, 1)
	a = m.M
	c = m.StepsLeft
	if gO == 0 {
		goto a3
	}
	m.StepsLeft = c - 1
	gP = Fn1969(m, l0, G, b4, b3, aA)
	a = m.M
	c = m.StepsLeft
	if gP != 0 {
		goto E
	}
	d = 0
	goto a
a4:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b1
	dQ = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(aN)
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b2
	iw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iw
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fR
	P = b + 328
	fS = *(*int32)(unsafe.Add(a, uint32(P)))
	ix = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(fS-16))) = ix
	fT = *(*int32)(unsafe.Add(a, uint32(P)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b+304)))
	*(*int64)(unsafe.Add(a, uint32(fT-8))) = a7
	if a7&-4294967296 != -498216206336 {
		goto q
	}
	aO = base.I32_wrap_i64(a7)
	fU = *(*int32)(unsafe.Add(a, uint32(aO)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+6)))
	if fX&2 == 0 {
		goto q
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	if dR&-4294967296 != -498216206336 {
		goto e
	}
	aP = base.I32_wrap_i64(dR)
	fY = *(*int32)(unsafe.Add(a, uint32(aP)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cz = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if base.B2i32(cz != 25515568)&base.B2i32(cz != 25515592) != 0 {
		goto e
	}
	dS = *(*int64)(unsafe.Add(a, uint32(aP+16)))
	if dS&96 != 0 {
		goto e
	}
	cA = base.I32_wrap_i64(dS)
	if cA&128|base.B2i32(cA&7 == 6) != 0 {
		goto e
	}
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(aP+32))))
	if dT == 0 {
		goto e
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dT))+8)))
	if f0&14 == 0 {
		goto q
	}
e:
	f1 = *(*int32)(unsafe.Add(a, uint32(P)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aO+56)))
	cB = *(*int32)(unsafe.Add(a, uint32(f2)+840))
	if cB != 0 {
		goto a5
	}
	cC = aO
a6:
	*(*int64)(unsafe.Add(a, uint32(f1-8))) = base.I64_extend_i32_u(cC) | -498216206336
q:
	m.StepsLeft = c - 1
	cD = Fn5155(m, l0, P, 0, aN)
	a = m.M
	c = m.StepsLeft
	if cD != 0 {
		goto a7
	}
a8:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f5
	cE = 0
	if cD == cE {
		d = cE
		goto a
	}
	aQ = cy
	aR = aN
	goto p
aN:
	fP = m.G0
	ag = fP - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ag))) = A - 1
	m.StepsLeft = c - 1
	fQ = Fn10873(m, 8584077, ag)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = fQ
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	iu = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	e4 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iu | -498216206336
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	cb = *(*int32)(unsafe.Add(a, uint32(e8)+20))
	if cb != 0 {
		goto ba
	}
bb:
	m.StepsLeft = c - 1
	e9 = Fn6978(m, l0, l1, Z, Y, l)
	a = m.M
	c = m.StepsLeft
	fa = *(*int32)(unsafe.Add(a, uint32(b)+328))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	if e9 != 0 {
		goto F
	}
	d = 0
	goto a
B:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if e2 != 0 {
		goto bc
	}
bd:
	b9 = 1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if base.B2i32(A == ca) == 0 {
		aE = ca
		aF = aF + 4
		A = A + b9
		goto aM
	}
	d = b9
	goto a
be:
	m.StepsLeft = c - 1
	e1 = m.T0[b8].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, Y, b0)
	a = m.M
	c = m.StepsLeft
	if e1 != 0 {
		goto B
	}
	d = 0
	goto a
aO:
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if b8 != 0 {
		goto be
	}
	goto aP
bc:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if e3&8 != 0 {
		goto a9
	}
	goto bd
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cd = N & 7
	if cd == 0 {
		goto bf
	}
	ce = 1
	if N&ce != 0 {
		U = base.I64_extend_i32_u(int32(uint32(N)>>(uint(ce)%32))) | -541165879296
		goto r
	}
	if cd != 4 {
		U = -523986010112
		goto r
	}
	U = base.I64_extend_i32_u(N&-8) | -485331304448
r:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	ff = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m.StepsLeft = c - 1
	fg = Fn1734(m, ff, l0, U)
	a = m.M
	c = m.StepsLeft
	if fg == 0 {
		goto bg
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = cf - 16
	ac = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	O = ac + 1
	fh = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(fh) < uint32(O) {
		goto bh
	}
	af = ac
	aI = cf
	aJ = aG
bi:
	if uint32(af) < uint32(O) {
		goto bj
	}
	cm = aI
bk:
	cn = cm + ac<<3
	dO = *(*int64)(unsafe.Add(a, uint32(cn)))
	if uint64(dO) < 18446743571198377984 {
		goto f
	}
	H = base.I32_wrap_i64(dO)
	co = H & -1048576
	fx = *(*int32)(unsafe.Add(a, uint32(co)))
	if fx != 0 {
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(co)+32))
	fz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fy)+8))))
	if fz == 0 {
		goto f
	}
	aL = H & -1048576
	fA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL|int32(uint32(H)>>6)&16380-192)))))
	if int32(uint32(fA)>>(uint(int32(uint32(H)>>3))%32))&1 != 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+16)))
	if fB == 1 {
		goto bl
	}
bm:
	fG = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(H&-4096)+4)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH<<2)+uint32(_consts[18])))
	m.StepsLeft = c - 1
	Fn3508(m, fG, H, fI)
	a = m.M
	c = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(cn))) = -523986010112
	if b6&1 == 0 {
		goto G
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fJ = *(*int32)(unsafe.Add(a, uint32(cq+1080)))
	if fJ != 0 {
		goto G
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	if dP&-4294967296 != -498216206336 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dP))))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	fK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if fK != 25380976 {
		goto g
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	fM = *(*int32)(unsafe.Add(a, uint32(fL+56)))
	ct = *(*int32)(unsafe.Add(a, uint32(fM)+516))
	if ct == 0 {
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if fN != ct {
		goto g
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+4)))
	if fO&15 != 0 {
		goto g
	}
	aQ = 0
	aR = 1
	goto p
bn:
	m.StepsLeft = c - 1
	fc = m.T0[cc].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, Z, Y, l)
	a = m.M
	c = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe
	if fc != 0 {
		goto F
	}
	d = 0
	goto a
ba:
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if cc != 0 {
		goto bn
	}
	goto bb
bf:
	U = base.I64_extend_i32_u(N) | -489626271744
	goto r
bg:
	d = 0
	goto a
bh:
	fi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(fi-8)))
	if fj != 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+9)))
	if fk&64 == 0 {
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(cg)))
	ad = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	ae = *(*int32)(unsafe.Add(a, uint32(fm+56)))
	fn = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if fn != j {
		goto bo
	}
	aH = ad + 1140
H:
	fr = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if fr != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn6407(m, l0, j)
	a = m.M
	c = m.StepsLeft
k:
	m.StepsLeft = c - 1
	fs = Fn6989(m, j, l0, O)
	a = m.M
	c = m.StepsLeft
	if fs == 0 {
		goto bp
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ci = ch - 16
	ft = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	af = ft
	aI = ch
	aJ = ci
	goto bi
bq:
	aH = ad + 1148
	goto H
bo:
	fo = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if fo != 0 {
		goto br
	}
bs:
	fq = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if j != fq {
		goto k
	}
	aH = ad + 1156
	goto H
br:
	fp = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	if j == fp {
		goto bq
	}
	goto bs
bp:
	d = 0
	goto a
bj:
	if uint32(af) < uint32(ac) {
		goto bt
	}
	cj = aI
bu:
	aK = cj + af<<3
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(aK))) = -506806140927
	ck = aK + 8
	cl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ck != cl+O<<3 {
		aK = ck
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cl-12))) = O
	fw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cm = fw
	goto bk
bt:
	fu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fu | 128
	fv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = fv
	goto bu
bl:
	fC = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+68))
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE+172)))
	if fD != fF {
		goto f
	}
	goto bm
I:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = base.I64_extend_i32_u(cx) | -498216206336
	aQ = 1
	aR = cw
	goto p
G:
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+4)))
	if iv<<32 != -523986010112 {
		goto a4
	}
	aM = 0
	m.StepsLeft = c - 1
	cv = Fn1976(m, l0, l2, l)
	a = m.M
	c = m.StepsLeft
	if cv == aM {
		d = aM
		goto a
	}
	cw = aM
	cx = cv
	goto I
g:
	m.StepsLeft = c - 1
	cu = Fn1976(m, l0, l2, l)
	a = m.M
	c = m.StepsLeft
	if cu != 0 {
		cw = 1
		cx = cu
		goto I
	}
	d = 0
	goto a
a5:
	cC = cB
	goto a6
a7:
	f3 = *(*int32)(unsafe.Add(a, uint32(P)))
	iy = *(*int64)(unsafe.Add(a, uint32(f3-16)))
	*(*int64)(unsafe.Add(a, uint32(l))) = iy
	goto a8
aT:
	m.StepsLeft = c - 1
	Fn1121(m, C, 4, f6)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = -532575944704
	m.StepsLeft = c - 1
	Fn1121(m, C, 5, B+8)
	a = m.M
	c = m.StepsLeft
	goto C
aU:
	d = 0
	goto a
aV:
	ah = base.I32_wrap_i64(dU)
	goto aY
aW:
	cJ = 0
	m.StepsLeft = c - 1
	Fn6734(m, l0, l, cJ)
	a = m.M
	c = m.StepsLeft
	cK = cJ
	goto aX
aZ:
	d = 0
	goto a
J:
	goto aS
l:
	dj = 1
	dk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dk != A {
		b5 = dk
		aC = A
		b6 = aR
		aa = aj
		ab = ak
		aD = aD + dj
		goto aL
	}
	d = dj
	goto a
E:
	g6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g6
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g7 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	c1 = g7 & 48
	if c1 != 0 {
		goto bw
	}
	t = cZ
bx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+4)))
	if g8&48 != 0 {
		goto by
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if g9 != 25437567 {
		goto bz
	}
	ha = *(*int32)(unsafe.Add(a, uint32(t&-1048576)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+672))
	hc = *(*int32)(unsafe.Add(a, uint32(c2)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if hb == hd {
		goto bA
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+9)))
	if he != 0 {
		D = 0
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if i == 0 {
		D = i
		goto d
	}
	a1 = i & -1048576
	hf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if hf != 0 {
		D = i
		goto d
	}
	c4 = a1 - -64
	hg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c4+int32(uint32(i)>>6)&16380-256)))))
	c5 = int32(uint32(i) >> 3)
	if int32(uint32(hg)>>(uint(c5)%32))&1 != 0 {
		D = i
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	hh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6)+8))))
	if hh != 0 {
		goto bB
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	if hi == 1 {
		D = i
		goto d
	}
	c7 = 1
	c8 = c5&131071 + c7
	hj = 0
	hk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c4+int32(uint32(c8)>>3)&32764-256)))))
	if int32(uint32(hk)>>(uint(c8)%32))&c7 == hj {
		D = i
		goto d
	}
	m.StepsLeft = c - 1
	Fn3593(m, i)
	a = m.M
	c = m.StepsLeft
	D = i
d:
	n = D
m:
	if n != 0 {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = n
	if n == 0 {
		goto bE
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+4)))
	if hl&48 != 0 {
		goto K
	}
	hm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hm != 25436536 {
		goto K
	}
	dl = 123
	goto J
h:
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b1
	dW = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b2
	iE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gR
	R = b + 328
	gS = *(*int32)(unsafe.Add(a, uint32(R)))
	iG = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(gS-16))) = iG
	gT = *(*int32)(unsafe.Add(a, uint32(R)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(gT-8))) = a9
	if a9&-4294967296 != -498216206336 {
		goto s
	}
	aZ = base.I32_wrap_i64(a9)
	gU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+6)))
	if gX&2 == 0 {
		goto s
	}
	dX = *(*int64)(unsafe.Add(a, uint32(L)))
	if dX&-4294967296 != -498216206336 {
		goto i
	}
	a0 = base.I32_wrap_i64(dX)
	gY = *(*int32)(unsafe.Add(a, uint32(a0)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	cU = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if base.B2i32(cU != 25515568)&base.B2i32(cU != 25515592) != 0 {
		goto i
	}
	dY = *(*int64)(unsafe.Add(a, uint32(a0+16)))
	if dY&96 != 0 {
		goto i
	}
	cV = base.I32_wrap_i64(dY)
	if cV&128|base.B2i32(cV&7 == 6) != 0 {
		goto i
	}
	dZ = int64(*(*uint32)(unsafe.Add(a, uint32(a0+32))))
	if dZ == 0 {
		goto i
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dZ))+8)))
	if g0&14 == 0 {
		goto s
	}
i:
	g1 = *(*int32)(unsafe.Add(a, uint32(R)))
	g2 = *(*int32)(unsafe.Add(a, uint32(aZ+56)))
	cW = *(*int32)(unsafe.Add(a, uint32(g2)+840))
	if cW != 0 {
		goto bF
	}
	cX = aZ
bG:
	*(*int64)(unsafe.Add(a, uint32(g1-8))) = base.I64_extend_i32_u(cX) | -498216206336
s:
	m.StepsLeft = c - 1
	cY = Fn5155(m, l0, R, 0, aY)
	a = m.M
	c = m.StepsLeft
	if cY != 0 {
		goto bH
	}
bI:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g5
	if cY == 0 {
		d = aY
		goto a
	}
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+260)))
	if iI<<32 != -498216206336 {
		aj = aa
		ak = ab
		goto l
	}
	goto E
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aX
	m.StepsLeft = c - 1
	gQ = Fn1969(m, l0, G, b4, b3, aA)
	a = m.M
	c = m.StepsLeft
	if gQ != 0 {
		aj = aa
		ak = ab
		goto l
	}
	d = 0
	goto a
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if Q != gJ {
		goto D
	}
	goto a1
a0:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[19])))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+1772))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(ah)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cL = *(*int32)(unsafe.Add(a, uint32(gg)+20))
	if cL != 0 {
		goto bK
	}
bL:
	m.StepsLeft = c - 1
	gh = Fn6978(m, l0, G, l, Z, L)
	a = m.M
	c = m.StepsLeft
	gi = *(*int32)(unsafe.Add(a, uint32(b)+328))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	if gh == 0 {
		d = 0
		goto a
	}
bM:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+244))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	if gr != 25380976 {
		goto h
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+224))
	if dV&-4294967296 != -498216206336 {
		goto h
	}
	aT = base.I32_wrap_i64(dV)
	gs = *(*int32)(unsafe.Add(a, uint32(aT)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	cN = *(*int32)(unsafe.Add(a, uint32(gt)))
	if base.B2i32(cN != 25515568)&base.B2i32(cN != 25515592) != 0 {
		goto h
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(aT+16))))
	if gu&96 != 0 {
		goto h
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aT+24)))
	if gv != 1012 {
		goto h
	}
	gw = m.G0
	g = gw - 16
	m.G0 = g
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = gx + 72
	gy = *(*int32)(unsafe.Add(a, uint32(aU)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy+56)))
	cO = *(*int32)(unsafe.Add(a, uint32(gz+512)))
	if cO != 0 {
		goto bN
	}
	m.StepsLeft = c - 1
	gB = Fn6632(m, l0, aU, 64, 1)
	a = m.M
	c = m.StepsLeft
	if gB == 0 {
		goto bO
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aU)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD+56)))
	cQ = *(*int32)(unsafe.Add(a, uint32(gE+512)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cQ
	cR = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cS
	if cQ == 0 {
		goto bP
	}
	cT = g + 12
bQ:
	m.StepsLeft = c - 1
	gF = Fn6881(m, l0, G, cT, 1018)
	a = m.M
	c = m.StepsLeft
	gG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = gF
	aV = gH
	aW = gG
L:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Q
	if Q != 0 {
		goto bJ
	}
	d = 0
	goto a
bR:
	m.StepsLeft = c - 1
	gk = m.T0[cM].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, G, l, Z, L)
	a = m.M
	c = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, uint32(b)+328))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gm
	if gk != 0 {
		goto bM
	}
	d = 0
	goto a
bK:
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	if cM != 0 {
		goto bR
	}
	goto bL
bP:
	Q = 0
	aV = cS
	aW = cR
	goto L
bN:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cO
	cP = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + cP
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gA
	cT = g + cP
	goto bQ
bO:
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	Q = 0
	aV = gC
	aW = l0 + 12
	goto L
a3:
	d = 0
	goto a
bF:
	cX = cW
	goto bG
bH:
	g3 = *(*int32)(unsafe.Add(a, uint32(R)))
	iH = *(*int64)(unsafe.Add(a, uint32(g3-16)))
	*(*int64)(unsafe.Add(a, uint32(L))) = iH
	goto bI
M:
	di = 0
	if df == di {
		d = di
		goto a
	}
	aj = dg
	ak = dh
	goto l
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = J
	if J != 0 {
		goto bS
	}
	de = 0
bT:
	*(*int32)(unsafe.Add(a, uint32(I)+84)) = de
	if a5 == 0 {
		df = a4
		dg = I
		dh = J
		goto M
	}
	hC = *(*int32)(unsafe.Add(a, uint32(a5)+792))
	*(*int32)(unsafe.Add(a, uint32(a5)+792)) = hC - 1
	if a4 != 0 {
		aj = I
		ak = J
		goto l
	}
	d = 0
	goto a
bw:
	dc = c0
	a2 = ab
	a3 = aa & -256
bU:
	dd = 1
	hu = *(*int32)(unsafe.Add(a, uint32(dc)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	if hv != 25380976 {
		ai = dd
		goto O
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l3)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if hz != 25380976 {
		ai = dd
		goto O
	}
	m.StepsLeft = c - 1
	hA = Fn2106(m, l0, G, aB)
	a = m.M
	c = m.StepsLeft
	ai = hA
O:
	if c1 != 0 {
		df = ai
		dg = a3
		dh = a2
		goto M
	}
	a4 = ai
	I = a3
	J = a2
	goto N
by:
	n = t
	goto m
bz:
	n = t
	goto m
bA:
	n = t
	goto m
bB:
	m.StepsLeft = c - 1
	Fn3537(m, i)
	a = m.M
	c = m.StepsLeft
	n = i
	goto m
bC:
	if n != t {
		t = n
		goto bx
	}
	goto bD
bE:
	dl = 124
	goto J
K:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hn = *(*int32)(unsafe.Add(a, uint32(c9)))
	S = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(S)+792))
	*(*int32)(unsafe.Add(a, uint32(S)+792)) = ho + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = S
	hp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = hp
	db = 0
	hq = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = c - 1
	hr = Fn6436(m, hq, l0, aB)
	a = m.M
	c = m.StepsLeft
	if hr != db {
		hs = *(*int32)(unsafe.Add(a, uint32(b)+244))
		ht = *(*int32)(unsafe.Add(a, uint32(hs)))
		dc = ht
		a2 = da
		a3 = l0
		goto bU
	}
	a4 = db
	I = l0
	J = da
	goto N
bS:
	hB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	de = hB
	goto bT
bV:
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	T = al
	goto j
aQ:
	m.StepsLeft = c - 1
	a6 = Fn2110(m, l0, bN, bO)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dp
	if a6 == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = base.I64_extend_i32_u(a6) | -498216206336
	dq = b + 336
	hY = m.G0
	e = hY - 80
	m.G0 = e
	dr = *(*int32)(unsafe.Add(a, uint32(bP)))
	if dr != 0 {
		goto bW
	}
	du = 1
	dv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dv == 0 {
		am = du
		goto t
	}
	dw = dv + 16
	d1 = *(*int64)(unsafe.Add(a, uint32(dw)))
	if d1&25 != 8 {
		am = du
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(dw))) = d1&4294967278 | -541165879280
	m.StepsLeft = c - 1
	h6 = Fn1951(m, l0, l3, dq)
	a = m.M
	c = m.StepsLeft
	am = h6
t:
	m.G0 = e + 80
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ia
	if am == 0 {
		T = al
		goto j
	}
	goto aR
bW:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 52
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = hZ
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(dr) | -498216206336
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 44
	d0 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = d0
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = d0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = l0 + 56
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 72
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h0
	iJ = *(*int64)(unsafe.Add(a, uint32(dq)))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = iJ
	dt = e + 16
	m.StepsLeft = c - 1
	h1 = Fn5157(m, l0, dt, 8637704, e+24, dt, ds)
	a = m.M
	c = m.StepsLeft
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h5
	am = h1
	goto t
T:
	m.StepsLeft = c - 1
	Fn1062(m, dN)
	a = m.M
	c = m.StepsLeft
	goto U
}
func Fn2097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d9, b, ea, bd, be, G, H, eb, f, bf, ec, bg, ed, ee, ef int32
	var bh, eg, eh, bi, bj, ei, u, ej, r, aw, bk, bl, ek, o, bm, v int32
	var w, bn, bo, bp, el, em, bq, ax, en, eo, ep, br, bs, bt, bu, eq int32
	var bv, er, es, et, X, eu, ev, ew, bw, bx, ay, by, bz, bA, ex, ey int32
	var s, az, bB, bC, ez, p, bD, x, y, bE, bF, bG, eA, eB, bH, aA int32
	var eC, eD, eE, bI, bJ, bK, bL, eF, bM, eG, eH, eI, Y, eJ, eK, eL int32
	var bN, bO, aB, bP, bQ, bR, bS, eM, h, eN, z, bT, bU, bV, eO, eP int32
	var q, eQ, bW, eR, eS, aC, bX, eT, eU, bY, eV, eW, aD, bZ, b0, eX int32
	var eY, b1, eZ, Z, e0, b2, b3, b4, aa, b5, b6, ab, aE, aF, O, I int32
	var l, b7, ac, b8, b9, aG, ad, ae, af, aH, aI, A, e1, e2, e3, e4 int32
	var e5, e6, ca, cb, e7, e8, e9, fa, cc, cd, fb, fc, fd, fe, ff, ce int32
	var cf, fg, fh, fi, fj, fk, fl, P, cg, ch, fm, fn, j, ci, aJ, ag int32
	var Q, fo, fp, fq, cj, fr, fs, ah, ft, ai, fu, fv, fw, fx, aK, fy int32
	var fz, ck, cl, fA, aL, aj, aM, fB, fC, cm, aN, cn, co, fD, cp, cq int32
	var J, cr, fE, fF, fG, aO, fH, cs, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var ct, fQ, cu, cv, fR, fS, fT, cw, fU, fV, cx, aP, cy, cz, cA, fW int32
	var ak, fX, fY, aQ, cB, R, fZ, f0, aR, f1, f2, f3, f4, aS, f5, f6 int32
	var cC, cD, f7, f8, f9, cE, cF, cG, ga, gb, gc, cH, aT, aU, gd, aV int32
	var ge, B, cI, cJ, C, cK, aW, gf, D, cL, cM, E, cN, gg, cO, cP int32
	var gh, cQ, al, gi, gj, gk, gl, gm, gn, gp, cR, cS, gq, gr, gs, gt int32
	var gu, gv, gw, gx, gy, gz, aX, gA, gB, cT, gC, gD, gE, g, gF, aY int32
	var gG, gH, cU, cV, gI, gJ, gK, gL, gM, cW, cX, cY, cZ, gN, gO, gP int32
	var S, aZ, a0, gQ, gR, a1, gS, gT, gU, gV, gW, gX, gY, gZ, a2, T int32
	var g0, g1, a3, g2, g3, g4, g5, a4, g6, g7, c0, c1, g8, g9, ha, c2 int32
	var c3, c4, hb, hc, hd, he, c5, c6, hf, c7, t, c8, hg, c9, hh, hi int32
	var hj, hk, hl, hm, i, a5, hn, da, ho, db, dc, hp, hq, dd, de, hr int32
	var hs, F, n, df, ht, hu, dg, hv, U, hw, hx, dh, hy, hz, hA, hB int32
	var di, a6, a7, dj, hC, hD, hE, hF, hG, hH, hI, am, a8, K, L, a9 int32
	var hJ, dk, hK, dl, dm, dn, do, an, ao, dp, dq, dr, ds, d, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int32
	var ap, h3, dt, h4, du, ba, dv, h5, dw, h6, e, dx, h7, h8, dy, dz int32
	var h9, ia, ib, ic, id, dA, dB, dC, ie, aq, ig, ih, ii, ij, dD, V int32
	var ik, il, im, in, io, ip, iq, ir, ar, dE, dF, dG, dH, is, it, as int32
	var dI, dJ, dK, dL, iu, iv, dM, dN, dO, dP, dQ, N, dR, dS, iw, ix int32
	var dT int32
	var iy, at, iz, iA, iB, au, av, iC, W, dU, dV, iD, dW, iE, iF, bb int64
	var dX, dY, dZ, iG, iH, iI, iJ, iK, d0, iL, d1, iM, d2, d3, iN, iO int64
	var iP, bc, d4, d5, d6, iQ, iR, d7, iS, d8 int64
	k = 0
	d9 = m.G0
	b = d9 - 416
	m.G0 = b
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = b + 124
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25358704
	be = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	G = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	H = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 356
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = be
	bf = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 240518168576
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+403)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = b + 328
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ec
	m.StepsLeft = c - 1
	ed = Fn6680(m, bg, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bf
	ee = *(*int32)(unsafe.Add(a, uint32(b)+356))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	bh = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if bh != 0 {
		goto Q
	}
R:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(eg))) = eh
	if ed != 0 {
		goto S
	}
	N = b
	dR = k
	dS = G
T:
	*(*int32)(unsafe.Add(a, uint32(N)+120)) = 25358724
	iw = *(*int32)(unsafe.Add(a, uint32(N)+124))
	ix = *(*int32)(unsafe.Add(a, uint32(N)+128))
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix
	dT = *(*int32)(unsafe.Add(a, uint32(N)+136))
	if dS != dT {
		goto U
	}
V:
	m.G0 = N + 416
	m.StepsLeft = c
	return dR
Q:
	m.StepsLeft = c - 1
	Fn1062(m, bh)
	a = m.M
	c = m.StepsLeft
	goto R
S:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bi
	bj = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	ei = 25516024
	u = b + 328
	ej = m.G0
	r = ej - 16
	m.G0 = r
	aw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bk == bj {
		goto W
	}
	o = bk
X:
	switch o {
	case 0, 9, 10, 11:
		goto Y
	case 1:
		goto Z
	case 2, 3, 4:
		v = 0
		w = o
		goto b
	case 5, 6, 7:
		goto aa
	default:
	case 13, 14, 15:
		goto ab
	case 17, 18, 19:
		goto ac
	case 21, 22, 23:
		goto ad
	case 25, 26, 27:
		bm = o
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = by
	if ay != 0 {
		goto af
	}
	dM = b
	dN = by
	dO = k
	dP = G
	dQ = f
ag:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dN
	N = dM
	dR = dO
	dS = dP
	goto T
b:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[12]))
	if bo == bn {
		ax = bn
		goto v
	}
	bp = 0
	el = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	if el == bp {
		ax = bp
		goto v
	}
	em = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if em&128 != 0 {
		goto ah
	}
	bq = 1
ai:
	ax = bq
v:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eo = *(*int32)(unsafe.Add(a, _consts[14]))
	ep = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = c - 1
	br = Fn5881(m, l0, ei, en, eo, v, ep)
	a = m.M
	c = m.StepsLeft
	bs = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = br
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bt
	if br != 0 {
		goto aj
	}
	bw = bt
	bx = bs
	ay = bi
ak:
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw
	m.G0 = r + 16
	goto ae
aa:
	v = 2
	w = o
	goto b
u:
	v = 16
	w = bm
	goto b
W:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if 16 < uint32(bl) {
		bm = 25
		goto u
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[16]))))
	o = ek
	goto X
ad:
	v = 12
	w = o
	goto b
ac:
	v = 8
	w = o
	goto b
Z:
	v = 7
	w = o
	goto b
ab:
	v = 6
	w = o
	goto b
Y:
	v = 4
	w = o
	goto b
ah:
	bq = 2
	goto ai
aj:
	bu = 1
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if eq != 0 {
		X = bu
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, _consts[12]))
	if bv == 0 {
		goto w
	}
	er = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	if er == 0 {
		goto w
	}
	es = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if es&16 == 0 {
		X = bu
		goto n
	}
w:
	if aw == 0 {
		goto al
	}
	et = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	X = et & 1
n:
	m.StepsLeft = c - 1
	eu = Fn1633(m, l0, (w+ax)&255, X, r+12, aw)
	a = m.M
	c = m.StepsLeft
	ev = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bw = ew
	bx = ev
	ay = eu
	goto ak
al:
	X = 0
	goto n
af:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bz
	bA = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(bA)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	ex = 25516024
	ey = m.G0
	s = ey - 16
	m.G0 = s
	az = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bB == bA {
		goto am
	}
	p = bB
an:
	switch p {
	case 0, 9, 10, 11:
		goto ao
	case 1:
		goto ap
	case 2, 3, 4:
		x = 0
		y = p
		goto c
	case 5, 6, 7:
		goto aq
	default:
	case 13, 14, 15:
		goto ar
	case 17, 18, 19:
		goto as
	case 21, 22, 23:
		goto at
	case 25, 26, 27:
		bD = p
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	if aB != 0 {
		goto av
	}
	as = b
	dI = bP
	dJ = k
	dK = G
	dL = f
aw:
	*(*int32)(unsafe.Add(a, uint32(dL))) = dI
	iu = *(*int32)(unsafe.Add(a, uint32(as)+112))
	iv = *(*int32)(unsafe.Add(a, uint32(as)+108))
	dM = as
	dN = iu
	dO = dJ
	dP = dK
	dQ = iv
	goto ag
c:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[12]))
	if bF == bE {
		aA = bE
		goto y
	}
	bG = 0
	eA = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	if eA == bG {
		aA = bG
		goto y
	}
	eB = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if eB&128 != 0 {
		goto ax
	}
	bH = 1
ay:
	aA = bH
y:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eD = *(*int32)(unsafe.Add(a, _consts[14]))
	eE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = c - 1
	bI = Fn5881(m, l0, ex, eC, eD, x, eE)
	a = m.M
	c = m.StepsLeft
	bJ = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bI
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bK
	if bI != 0 {
		goto az
	}
	bN = bK
	bO = bJ
	aB = bz
aA:
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	m.G0 = s + 16
	goto au
aq:
	x = 2
	y = p
	goto c
x:
	x = 16
	y = bD
	goto c
am:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if 16 < uint32(bC) {
		bD = 25
		goto x
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[16]))))
	p = ez
	goto an
at:
	x = 12
	y = p
	goto c
as:
	x = 8
	y = p
	goto c
ap:
	x = 7
	y = p
	goto c
ar:
	x = 6
	y = p
	goto c
ao:
	x = 4
	y = p
	goto c
ax:
	bH = 2
	goto ay
az:
	bL = 1
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	if eF != 0 {
		Y = bL
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, _consts[12]))
	if bM == 0 {
		goto z
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bM)+24))
	if eG == 0 {
		goto z
	}
	eH = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if eH&16 == 0 {
		Y = bL
		goto o
	}
z:
	if az == 0 {
		goto aB
	}
	eI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Y = eI & 1
o:
	m.StepsLeft = c - 1
	eJ = Fn1633(m, l0, (y+aA)&255, Y, s+12, az)
	a = m.M
	c = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bN = eL
	bO = eK
	aB = eJ
	goto aA
aB:
	Y = 0
	goto o
av:
	bQ = b + 116
	bR = b + 104
	bS = l3 + 4
	eM = m.G0
	h = eM - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	eN = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(eN)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	m.StepsLeft = c - 1
	z = Fn6851(m, l0, 25377616, 8637760, h)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto aC
	}
aD:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bU = b + 84
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bT
	if z != 0 {
		goto aE
	}
	ar = b
	dE = bT
	dF = k
	dG = G
	dH = f
aF:
	*(*int32)(unsafe.Add(a, uint32(dH))) = dE
	is = *(*int32)(unsafe.Add(a, uint32(ar)+100))
	it = *(*int32)(unsafe.Add(a, uint32(ar)+96))
	as = ar
	dI = is
	dJ = dF
	dK = dG
	dL = it
	goto aw
aC:
	iy = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	at = -498216206336
	*(*int64)(unsafe.Add(a, uint32(h))) = iy | at
	m.StepsLeft = c - 1
	Fn1206(m, z, 0, h)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(z+24))) = -541165879295
	iz = int64(*(*uint32)(unsafe.Add(a, uint32(bR))))
	*(*int64)(unsafe.Add(a, uint32(h))) = iz | at
	m.StepsLeft = c - 1
	Fn1206(m, z, 2, h)
	a = m.M
	c = m.StepsLeft
	iA = int64(*(*uint32)(unsafe.Add(a, uint32(bS))))
	*(*int64)(unsafe.Add(a, uint32(h))) = iA | at
	m.StepsLeft = c - 1
	Fn1206(m, z, 3, h)
	a = m.M
	c = m.StepsLeft
	iB = int64(*(*uint32)(unsafe.Add(a, uint32(bQ))))
	*(*int64)(unsafe.Add(a, uint32(h))) = iB | at
	m.StepsLeft = c - 1
	Fn1206(m, z, 4, h)
	a = m.M
	c = m.StepsLeft
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	bV = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bV
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25377396
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eP
	q = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eQ
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eR = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	eS = *(*int32)(unsafe.Add(a, uint32(eR+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(eS)+512))
	if aC != 0 {
		goto aG
	}
	bX = bW + 72
	m.StepsLeft = c - 1
	eT = Fn6632(m, l0, bX, 64, 1)
	a = m.M
	c = m.StepsLeft
	if eT == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = f
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bY
	eV = *(*int32)(unsafe.Add(a, uint32(bX)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV+56)))
	aD = *(*int32)(unsafe.Add(a, uint32(eW)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aD
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 316
	if aD == 0 {
		dD = bY
		goto A
	}
	bZ = aD
aI:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bZ == b0 {
		goto aJ
	}
	b1 = 0
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = q
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_extend_i32_u(b0) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = q
	av = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b + 280
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = f
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 316
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 216
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 236
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 184
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 25380696
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b2 == Z {
		goto aL
	}
	b3 = b + 92
	b4 = b + 40
	aa = b + 80
	b5 = b + 348
	b6 = b + 376
	ab = b + 336
	aE = b + 192
	aF = b + 212
	O = b + 224
	I = b + 244
	l = b + 256
	b7 = b + 272
	ac = b + 288
	b8 = b2
	b9 = b1
	aG = 0
	ad = k
	ae = k
	af = k
aM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aH = b8
	aI = aG << 2
	A = aG + 1
aN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aH) <= uint32(A-1) {
		goto aO
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+aI)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	ca = *(*int32)(unsafe.Add(a, uint32(e6)+20))
	if ca != 0 {
		goto aP
	}
aQ:
	m.StepsLeft = c - 1
	e7 = Fn7007(m, l0, l1, aa, b4)
	a = m.M
	c = m.StepsLeft
	if e7 != 0 {
		goto B
	}
	d = 0
a:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(b)+216))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(b)+236))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(b)+264))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(b)+280))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h2
	ap = 0
	if d == ap {
		V = ap
		goto j
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dt = h3 + 24
	h4 = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = h4 - 1
	*(*int64)(unsafe.Add(a, uint32(dt))) = base.I64_extend_i32_u(du) | -541165879296
	if du == 0 {
		goto aR
	}
aS:
	V = 1
j:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+8))
	il = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ik))) = il
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25377396
	im = *(*int32)(unsafe.Add(a, uint32(b)+28))
	in = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(im))) = in
	io = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(io))) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ar = b
	dE = iq
	dF = V
	dG = G
	dH = ir
	goto aF
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = dD
	V = 0
	goto j
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aC
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 316
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bU
	bZ = aC
	goto aI
aH:
	eU = *(*int32)(unsafe.Add(a, uint32(f)))
	dD = eU
	goto A
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+1080)))
	b1 = base.B2i32(eY == 0)
	goto aK
aL:
	d = 1
	goto a
aT:
	ds = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, dr, ds, 1)
	a = m.M
	c = m.StepsLeft
	d = ds
	goto a
p:
	gd = 8637704
	aV = 0
	ge = m.G0
	B = ge - 16
	m.G0 = B
	cI = 1
	cJ = 8637760
	m.StepsLeft = c - 1
	C = Fn6769(m, l0, 1031, cI, aV, cJ, 25380944, cJ, cI, aV)
	a = m.M
	c = m.StepsLeft
	if C == aV {
		goto C
	}
	iH = int64(*(*uint32)(unsafe.Add(a, _consts[17])))
	if iH<<32 == -498216206336 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(ae) | -541165879296
	cK = B + 8
	m.StepsLeft = c - 1
	Fn1121(m, C, 4, cK)
	a = m.M
	c = m.StepsLeft
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(b3))))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = iI | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, C, 5, cK)
	a = m.M
	c = m.StepsLeft
C:
	m.G0 = B + 16
	if C == 0 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = base.I64_extend_i32_u(C) | -498216206336
	aW = 0
	gf = m.G0
	D = gf - 16
	m.G0 = D
	cL = 1
	cM = 8637760
	m.StepsLeft = c - 1
	E = Fn6769(m, l0, 1032, cL, aW, cM, 25380944, cM, cL, aW)
	a = m.M
	c = m.StepsLeft
	if E == aW {
		goto D
	}
	iJ = int64(*(*uint32)(unsafe.Add(a, uint32(ac)+4)))
	if iJ<<32 == -498216206336 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(ae) | -541165879296
	cN = D + 8
	m.StepsLeft = c - 1
	Fn1121(m, E, 4, cN)
	a = m.M
	c = m.StepsLeft
	iK = int64(*(*uint32)(unsafe.Add(a, uint32(b3))))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = iK | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, E, 5, cN)
	a = m.M
	c = m.StepsLeft
D:
	m.G0 = D + 16
	if E == 0 {
		goto aX
	}
	d0 = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = base.I64_extend_i32_u(E) | d0
	gg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cO = gg + 24
	iL = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(cO))) = (iL+1)&4294967295 | -541165879296
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	if d1&-4294967296 == d0 {
		goto aY
	}
	iM = *(*int64)(unsafe.Add(a, uint32(l)))
	if iM&-17179869184 == -532575944704 {
		goto aZ
	}
	m.StepsLeft = c - 1
	gh = Fn6871(m, l0, l)
	a = m.M
	c = m.StepsLeft
	cQ = gh
a0:
	al = cQ
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = al
	if al == 0 {
		goto a2
	}
	if aT != 0 {
		goto a3
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 0
a4:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	gS = *(*int32)(unsafe.Add(a, uint32(a1)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	if gU != 25380976 {
		goto E
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(a1+16))))
	if gV&8 == 0 {
		goto a5
	}
E:
	m.StepsLeft = c - 1
	gW = Fn1967(m, l0, aF, aE, 1)
	a = m.M
	c = m.StepsLeft
	if gW == 0 {
		goto a6
	}
	m.StepsLeft = c - 1
	gX = Fn1969(m, l0, I, ac, b7, aE)
	a = m.M
	c = m.StepsLeft
	if gX != 0 {
		goto F
	}
	d = 0
	goto a
a7:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b5
	dW = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = H
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(aQ)
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b6
	iE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iE
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fY
	R = b + 328
	fZ = *(*int32)(unsafe.Add(a, uint32(R)))
	iF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(fZ-16))) = iF
	f0 = *(*int32)(unsafe.Add(a, uint32(R)))
	bb = *(*int64)(unsafe.Add(a, uint32(b+304)))
	*(*int64)(unsafe.Add(a, uint32(f0-8))) = bb
	if bb&-4294967296 != -498216206336 {
		goto q
	}
	aR = base.I32_wrap_i64(bb)
	f1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+6)))
	if f4&2 == 0 {
		goto q
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	if dX&-4294967296 != -498216206336 {
		goto e
	}
	aS = base.I32_wrap_i64(dX)
	f5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cC = *(*int32)(unsafe.Add(a, uint32(f6)))
	if base.B2i32(cC != 25515568)&base.B2i32(cC != 25515592) != 0 {
		goto e
	}
	dY = *(*int64)(unsafe.Add(a, uint32(aS+16)))
	if dY&96 != 0 {
		goto e
	}
	cD = base.I32_wrap_i64(dY)
	if cD&128|base.B2i32(cD&7 == 6) != 0 {
		goto e
	}
	dZ = int64(*(*uint32)(unsafe.Add(a, uint32(aS+32))))
	if dZ == 0 {
		goto e
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dZ))+8)))
	if f7&14 == 0 {
		goto q
	}
e:
	f8 = *(*int32)(unsafe.Add(a, uint32(R)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aR+56)))
	cE = *(*int32)(unsafe.Add(a, uint32(f9)+840))
	if cE != 0 {
		goto a8
	}
	cF = aR
a9:
	*(*int64)(unsafe.Add(a, uint32(f8-8))) = base.I64_extend_i32_u(cF) | -498216206336
q:
	m.StepsLeft = c - 1
	cG = Fn5155(m, l0, R, 0, aQ)
	a = m.M
	c = m.StepsLeft
	if cG != 0 {
		goto ba
	}
bb:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+348))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gc
	cH = 0
	if cG == cH {
		d = cH
		goto a
	}
	aT = cB
	aU = aQ
	goto p
aO:
	fW = m.G0
	ak = fW - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ak))) = A - 1
	m.StepsLeft = c - 1
	fX = Fn10873(m, 8584077, ak)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = fX
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	iC = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	fb = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iC | -498216206336
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	ce = *(*int32)(unsafe.Add(a, uint32(ff)+20))
	if ce != 0 {
		goto bd
	}
be:
	m.StepsLeft = c - 1
	fg = Fn6978(m, l0, l1, ab, aa, l)
	a = m.M
	c = m.StepsLeft
	fh = *(*int32)(unsafe.Add(a, uint32(b)+328))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi
	if fg != 0 {
		goto G
	}
	d = 0
	goto a
B:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if e9 != 0 {
		goto bf
	}
bg:
	cc = 1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if base.B2i32(A == cd) == 0 {
		aH = cd
		aI = aI + 4
		A = A + cc
		goto aN
	}
	d = cc
	goto a
bh:
	m.StepsLeft = c - 1
	e8 = m.T0[cb].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, aa, b4)
	a = m.M
	c = m.StepsLeft
	if e8 != 0 {
		goto B
	}
	d = 0
	goto a
aP:
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	if cb != 0 {
		goto bh
	}
	goto aQ
bf:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if fa&8 != 0 {
		goto bc
	}
	goto bg
G:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cg = P & 7
	if cg == 0 {
		goto bi
	}
	ch = 1
	if P&ch != 0 {
		W = base.I64_extend_i32_u(int32(uint32(P)>>(uint(ch)%32))) | -541165879296
		goto r
	}
	if cg != 4 {
		W = -523986010112
		goto r
	}
	W = base.I64_extend_i32_u(P&-8) | -485331304448
r:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	fm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m.StepsLeft = c - 1
	fn = Fn1734(m, fm, l0, W)
	a = m.M
	c = m.StepsLeft
	if fn == 0 {
		goto bj
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aJ = ci - 16
	ag = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	Q = ag + 1
	fo = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(fo) < uint32(Q) {
		goto bk
	}
	aL = aJ
	aj = ag
	aM = ci
bl:
	if uint32(aj) < uint32(Q) {
		goto bm
	}
	cp = aM
bn:
	cq = cp + ag<<3
	dU = *(*int64)(unsafe.Add(a, uint32(cq)))
	if uint64(dU) < 18446743571198377984 {
		goto f
	}
	J = base.I32_wrap_i64(dU)
	cr = J & -1048576
	fE = *(*int32)(unsafe.Add(a, uint32(cr)))
	if fE != 0 {
		goto f
	}
	fF = *(*int32)(unsafe.Add(a, uint32(cr)+32))
	fG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fF)+8))))
	if fG == 0 {
		goto f
	}
	aO = J & -1048576
	fH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO|int32(uint32(J)>>6)&16380-192)))))
	if int32(uint32(fH)>>(uint(int32(uint32(J)>>3))%32))&1 != 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+16)))
	if fI == 1 {
		goto bo
	}
bp:
	fN = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(J&-4096)+4)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO<<2)+uint32(_consts[18])))
	m.StepsLeft = c - 1
	Fn3508(m, fN, J, fP)
	a = m.M
	c = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(cq))) = -523986010112
	if b9&1 == 0 {
		goto H
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fQ = *(*int32)(unsafe.Add(a, uint32(ct+1080)))
	if fQ != 0 {
		goto H
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	if dV&-4294967296 != -498216206336 {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dV))))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	fR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if fR != 25380976 {
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	fT = *(*int32)(unsafe.Add(a, uint32(fS+56)))
	cw = *(*int32)(unsafe.Add(a, uint32(fT)+516))
	if cw == 0 {
		goto g
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if fU != cw {
		goto g
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+4)))
	if fV&15 != 0 {
		goto g
	}
	aT = 0
	aU = 1
	goto p
bq:
	m.StepsLeft = c - 1
	fj = m.T0[cf].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, ab, aa, l)
	a = m.M
	c = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(b)+328))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	if fj != 0 {
		goto G
	}
	d = 0
	goto a
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if cf != 0 {
		goto bq
	}
	goto be
bi:
	W = base.I64_extend_i32_u(P) | -489626271744
	goto r
bj:
	d = 0
	goto a
bk:
	fp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(fp-8)))
	if fq != 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+9)))
	if fr&64 == 0 {
		goto k
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cj)))
	ah = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(ft+56)))
	fu = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if fu != j {
		goto br
	}
	aK = ah + 1140
I:
	fy = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if fy != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn6407(m, l0, j)
	a = m.M
	c = m.StepsLeft
k:
	m.StepsLeft = c - 1
	fz = Fn6989(m, j, l0, Q)
	a = m.M
	c = m.StepsLeft
	if fz == 0 {
		goto bs
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cl = ck - 16
	fA = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aL = cl
	aj = fA
	aM = ck
	goto bl
bt:
	aK = ah + 1148
	goto I
br:
	fv = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if fv != 0 {
		goto bu
	}
bv:
	fx = *(*int32)(unsafe.Add(a, uint32(ai)+84))
	if j != fx {
		goto k
	}
	aK = ah + 1156
	goto I
bu:
	fw = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	if j == fw {
		goto bt
	}
	goto bv
bs:
	d = 0
	goto a
bm:
	if uint32(aj) < uint32(ag) {
		goto bw
	}
	cm = aM
bx:
	aN = cm + aj<<3
by:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(aN))) = -506806140927
	cn = aN + 8
	co = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cn != co+Q<<3 {
		aN = cn
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(co-12))) = Q
	fD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cp = fD
	goto bn
bw:
	fB = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = fB | 128
	fC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cm = fC
	goto bx
bo:
	fJ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+68))
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL+172)))
	if fK != fM {
		goto f
	}
	goto bp
J:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = base.I64_extend_i32_u(cA) | -498216206336
	aT = 1
	aU = cz
	goto p
H:
	iD = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+4)))
	if iD<<32 != -523986010112 {
		goto a7
	}
	aP = 0
	m.StepsLeft = c - 1
	cy = Fn1976(m, l0, l2, l)
	a = m.M
	c = m.StepsLeft
	if cy == aP {
		d = aP
		goto a
	}
	cz = aP
	cA = cy
	goto J
g:
	m.StepsLeft = c - 1
	cx = Fn1976(m, l0, l2, l)
	a = m.M
	c = m.StepsLeft
	if cx != 0 {
		cz = 1
		cA = cx
		goto J
	}
	d = 0
	goto a
a8:
	cF = cE
	goto a9
ba:
	ga = *(*int32)(unsafe.Add(a, uint32(R)))
	iG = *(*int64)(unsafe.Add(a, uint32(ga-16)))
	*(*int64)(unsafe.Add(a, uint32(l))) = iG
	goto bb
aU:
	m.StepsLeft = c - 1
	Fn1121(m, C, 4, gd)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = -532575944704
	m.StepsLeft = c - 1
	Fn1121(m, C, 5, B+8)
	a = m.M
	c = m.StepsLeft
	goto C
aV:
	d = 0
	goto a
aW:
	m.StepsLeft = c - 1
	Fn1121(m, E, 4, ac)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = -532575944704
	m.StepsLeft = c - 1
	Fn1121(m, E, 5, D+8)
	a = m.M
	c = m.StepsLeft
	goto D
aX:
	d = 0
	goto a
aY:
	al = base.I32_wrap_i64(d1)
	goto a1
aZ:
	cP = 0
	m.StepsLeft = c - 1
	Fn6734(m, l0, l, cP)
	a = m.M
	c = m.StepsLeft
	cQ = cP
	goto a0
a2:
	d = 0
	goto a
K:
	goto aT
l:
	dp = 1
	dq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dq != A {
		b8 = dq
		b9 = aU
		aG = A
		ad = an
		ae = ae + dp
		af = ao
		goto aM
	}
	d = dp
	goto a
F:
	he = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = he
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	hf = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	c7 = hf & 48
	if c7 != 0 {
		goto bz
	}
	t = c5
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+4)))
	if hg&48 != 0 {
		goto bB
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if hh != 25437567 {
		goto bC
	}
	hi = *(*int32)(unsafe.Add(a, uint32(t&-1048576)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+672))
	hk = *(*int32)(unsafe.Add(a, uint32(c8)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	if hj == hl {
		goto bD
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+9)))
	if hm != 0 {
		F = 0
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if i == 0 {
		F = i
		goto d
	}
	a5 = i & -1048576
	hn = *(*int32)(unsafe.Add(a, uint32(a5)))
	if hn != 0 {
		F = i
		goto d
	}
	da = a5 - -64
	ho = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(da+int32(uint32(i)>>6)&16380-256)))))
	db = int32(uint32(i) >> 3)
	if int32(uint32(ho)>>(uint(db)%32))&1 != 0 {
		F = i
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	hp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dc)+8))))
	if hp != 0 {
		goto bE
	}
	hq = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	if hq == 1 {
		F = i
		goto d
	}
	dd = 1
	de = db&131071 + dd
	hr = 0
	hs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(da+int32(uint32(de)>>3)&32764-256)))))
	if int32(uint32(hs)>>(uint(de)%32))&dd == hr {
		F = i
		goto d
	}
	m.StepsLeft = c - 1
	Fn3593(m, i)
	a = m.M
	c = m.StepsLeft
	F = i
d:
	n = F
m:
	if n != 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = n
	if n == 0 {
		goto bH
	}
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(df)+4)))
	if ht&48 != 0 {
		goto L
	}
	hu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hu != 25436536 {
		goto L
	}
	dr = 123
	goto K
h:
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b5
	d3 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = H
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b6
	iN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iO
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gZ
	T = b + 328
	g0 = *(*int32)(unsafe.Add(a, uint32(T)))
	iP = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(g0-16))) = iP
	g1 = *(*int32)(unsafe.Add(a, uint32(T)))
	bc = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(g1-8))) = bc
	if bc&-4294967296 != -498216206336 {
		goto s
	}
	a3 = base.I32_wrap_i64(bc)
	g2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+6)))
	if g5&2 == 0 {
		goto s
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(O)))
	if d4&-4294967296 != -498216206336 {
		goto i
	}
	a4 = base.I32_wrap_i64(d4)
	g6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	c0 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if base.B2i32(c0 != 25515568)&base.B2i32(c0 != 25515592) != 0 {
		goto i
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(a4+16)))
	if d5&96 != 0 {
		goto i
	}
	c1 = base.I32_wrap_i64(d5)
	if c1&128|base.B2i32(c1&7 == 6) != 0 {
		goto i
	}
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(a4+32))))
	if d6 == 0 {
		goto i
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(d6))+8)))
	if g8&14 == 0 {
		goto s
	}
i:
	g9 = *(*int32)(unsafe.Add(a, uint32(T)))
	ha = *(*int32)(unsafe.Add(a, uint32(a3+56)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ha)+840))
	if c2 != 0 {
		goto bI
	}
	c3 = a3
bJ:
	*(*int64)(unsafe.Add(a, uint32(g9-8))) = base.I64_extend_i32_u(c3) | -498216206336
s:
	m.StepsLeft = c - 1
	c4 = Fn5155(m, l0, T, 0, a2)
	a = m.M
	c = m.StepsLeft
	if c4 != 0 {
		goto bK
	}
bL:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+348))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(hc))) = hd
	if c4 == 0 {
		d = a2
		goto a
	}
	iR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+260)))
	if iR<<32 != -498216206336 {
		an = ad
		ao = af
		goto l
	}
	goto F
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a1
	m.StepsLeft = c - 1
	gY = Fn1969(m, l0, I, ac, b7, aE)
	a = m.M
	c = m.StepsLeft
	if gY != 0 {
		an = ad
		ao = af
		goto l
	}
	d = 0
	goto a
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if S != gR {
		goto E
	}
	goto a4
a3:
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[19])))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+1772))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(al)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cR = *(*int32)(unsafe.Add(a, uint32(gp)+20))
	if cR != 0 {
		goto bN
	}
bO:
	m.StepsLeft = c - 1
	gq = Fn6978(m, l0, I, l, ab, O)
	a = m.M
	c = m.StepsLeft
	gr = *(*int32)(unsafe.Add(a, uint32(b)+328))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs
	if gq == 0 {
		d = 0
		goto a
	}
bP:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	if gz != 25380976 {
		goto h
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	if d2&-4294967296 != -498216206336 {
		goto h
	}
	aX = base.I32_wrap_i64(d2)
	gA = *(*int32)(unsafe.Add(a, uint32(aX)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	cT = *(*int32)(unsafe.Add(a, uint32(gB)))
	if base.B2i32(cT != 25515568)&base.B2i32(cT != 25515592) != 0 {
		goto h
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	if gC&96 != 0 {
		goto h
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aX+24)))
	if gD != 1012 {
		goto h
	}
	gE = m.G0
	g = gE - 16
	m.G0 = g
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aY = gF + 72
	gG = *(*int32)(unsafe.Add(a, uint32(aY)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG+56)))
	cU = *(*int32)(unsafe.Add(a, uint32(gH+512)))
	if cU != 0 {
		goto bQ
	}
	m.StepsLeft = c - 1
	gJ = Fn6632(m, l0, aY, 64, 1)
	a = m.M
	c = m.StepsLeft
	if gJ == 0 {
		goto bR
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aY)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL+56)))
	cW = *(*int32)(unsafe.Add(a, uint32(gM+512)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cW
	cX = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cY
	if cW == 0 {
		goto bS
	}
	cZ = g + 12
bT:
	m.StepsLeft = c - 1
	gN = Fn6881(m, l0, I, cZ, 1018)
	a = m.M
	c = m.StepsLeft
	gO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = gN
	aZ = gP
	a0 = gO
M:
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = S
	if S != 0 {
		goto bM
	}
	d = 0
	goto a
bU:
	m.StepsLeft = c - 1
	gt = m.T0[cS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, I, l, ab, O)
	a = m.M
	c = m.StepsLeft
	gu = *(*int32)(unsafe.Add(a, uint32(b)+328))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gv
	if gt != 0 {
		goto bP
	}
	d = 0
	goto a
bN:
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if cS != 0 {
		goto bU
	}
	goto bO
bS:
	S = 0
	aZ = cY
	a0 = cX
	goto M
bQ:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cU
	cV = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + cV
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gI
	cZ = g + cV
	goto bT
bR:
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	S = 0
	aZ = gK
	a0 = l0 + 12
	goto M
a6:
	d = 0
	goto a
bI:
	c3 = c2
	goto bJ
bK:
	hb = *(*int32)(unsafe.Add(a, uint32(T)))
	iQ = *(*int64)(unsafe.Add(a, uint32(hb-16)))
	*(*int64)(unsafe.Add(a, uint32(O))) = iQ
	goto bL
N:
	do = 0
	if dl == do {
		d = do
		goto a
	}
	an = dm
	ao = dn
	goto l
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+88))
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = L
	if L != 0 {
		goto bV
	}
	dk = 0
bW:
	*(*int32)(unsafe.Add(a, uint32(K)+84)) = dk
	if a9 == 0 {
		dl = a8
		dm = K
		dn = L
		goto N
	}
	hK = *(*int32)(unsafe.Add(a, uint32(a9)+792))
	*(*int32)(unsafe.Add(a, uint32(a9)+792)) = hK - 1
	if a8 != 0 {
		an = K
		ao = L
		goto l
	}
	d = 0
	goto a
bz:
	di = c6
	a6 = af
	a7 = ad & -256
bX:
	dj = 1
	hC = *(*int32)(unsafe.Add(a, uint32(di)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	if hD != 25380976 {
		am = dj
		goto P
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l3)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	if hH != 25380976 {
		am = dj
		goto P
	}
	m.StepsLeft = c - 1
	hI = Fn2106(m, l0, I, aF)
	a = m.M
	c = m.StepsLeft
	am = hI
P:
	if c7 != 0 {
		dl = am
		dm = a7
		dn = a6
		goto N
	}
	a8 = am
	K = a7
	L = a6
	goto O
bB:
	n = t
	goto m
bC:
	n = t
	goto m
bD:
	n = t
	goto m
bE:
	m.StepsLeft = c - 1
	Fn3537(m, i)
	a = m.M
	c = m.StepsLeft
	n = i
	goto m
bF:
	if t != n {
		t = n
		goto bA
	}
	goto bG
bH:
	dr = 124
	goto K
L:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hv = *(*int32)(unsafe.Add(a, uint32(df)))
	U = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(U)+792))
	*(*int32)(unsafe.Add(a, uint32(U)+792)) = hw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = U
	hx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = hx
	dh = 0
	hy = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = c - 1
	hz = Fn6436(m, hy, l0, aF)
	a = m.M
	c = m.StepsLeft
	if hz != dh {
		hA = *(*int32)(unsafe.Add(a, uint32(b)+244))
		hB = *(*int32)(unsafe.Add(a, uint32(hA)))
		di = hB
		a6 = dg
		a7 = l0
		goto bX
	}
	a8 = dh
	K = l0
	L = dg
	goto O
bV:
	hJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dk = hJ
	goto bW
bY:
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	V = ap
	goto j
aR:
	m.StepsLeft = c - 1
	ba = Fn2110(m, l0, bQ, bR)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ba
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dv
	if ba == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = base.I64_extend_i32_u(ba) | -498216206336
	dw = b + 336
	h6 = m.G0
	e = h6 - 80
	m.G0 = e
	dx = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dx != 0 {
		goto bZ
	}
	dA = 1
	dB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dB == 0 {
		aq = dA
		goto t
	}
	dC = dB + 16
	d8 = *(*int64)(unsafe.Add(a, uint32(dC)))
	if d8&25 != 8 {
		aq = dA
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(dC))) = d8&4294967278 | -541165879280
	m.StepsLeft = c - 1
	ie = Fn1951(m, l0, l3, dw)
	a = m.M
	c = m.StepsLeft
	aq = ie
t:
	m.G0 = e + 80
	ig = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ij
	if aq == 0 {
		V = ap
		goto j
	}
	goto aS
bZ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 52
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h7
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(dx) | -498216206336
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 44
	d7 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = d7
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = d7
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = l0 + 56
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(dy)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 72
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h8
	iS = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = iS
	dz = e + 16
	m.StepsLeft = c - 1
	h9 = Fn5157(m, l0, dz, 8637704, e+24, dz, dy)
	a = m.M
	c = m.StepsLeft
	ia = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ib = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(e)+8))
	id = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ic))) = id
	aq = h9
	goto t
U:
	m.StepsLeft = c - 1
	Fn1062(m, dT)
	a = m.M
	c = m.StepsLeft
	goto V
}
func Fn2317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var c5, b, aZ, Z, aa, ab, L, c6, c7, ac, a0, a1, A, ad, a2, c8 int32
	var a3, B, ae, d, af, c9, a4, j, a5, a6, ag, ah, a7, ai, aj, p int32
	var a8, C, ak, a9, ba, al, da, bb, D, E, bc, bd, k, be, bf, am int32
	var db, dc, bg, dd, an, de, N, bh, bi, df, dg, dh, di, bj, ao, bk int32
	var dj, dk, dl, dm, bl, ap, bm, bn, dn, do, bo, aq, bp, bq, dp, dq int32
	var br, O, w, x, bs, P, bt, bu, Q, ar, q, dr, ds, dt, du, as int32
	var bv, bw, bx, by, at, au, dv, bz, R, S, bA, dw, dx, dy, bB, av int32
	var bC, dz, dA, dB, dC, bD, aw, bE, dD, dE, dF, dG, bF, ax, bG, bH int32
	var dH, dI, bI, ay, bJ, bK, dJ, bL, dK, T, bM, az, dL, bN, h, bO int32
	var bP, aA, aB, bQ, bR, l, f, r, n, aC, dM, bS, dN, dO, bT, bU int32
	var aD, dP, bV, aE, dQ, bW, y, s, t, bX, o, bY, dR, dS, aF, dT int32
	var z, dU, bZ, dV, dW, F, b0, dX, dY, dZ, d0, d1, U, b1, b2, d2 int32
	var d3, d4, d5, b3, aG, b4, d6, d7, d8, d9, b5, aH, b6, b7, ea, eb int32
	var b8, aI, b9, ca, ec, ed, cb, V, i, u, e, aJ, ee, cc, cd, ef int32
	var eg, ce, G, cf, cg, eh, ei, ch, ej, ci, cj, ek, el, em, en, ck int32
	var aK, cl, eo, W, X, cm, ep, eq, er, cn, aL, co, es, et, eu, ev int32
	var cp, aM, cq, cr, ew, ex, cs, aN, ct, cu, ey, ez, eA, eB, cv, aO int32
	var cw, eC, eD, eE, eF, cx, aP, cy, cz, eG, eH, cA, aQ, cB, cC, eI int32
	var eJ, cD, aR, cE, cF, eK, eL, cG, aS, cH, cI, eM, cJ, eN, Y, H int32
	var cK, I, cL, cM, eO, eP, cN, eQ, J, aT, v, eR, eS, eT, eU, aU int32
	var cO, cP, cQ, cR, aV, aW, eV, cS, cT, cU, K, eW, cV, cW, eX, cX int32
	var eY, eZ, e0, aX, e1, cY, e2, g, e3, cZ, c0, c1, e4, e5, c2, c3 int32
	var c4, aY int32
	var e6, e7 int64
	c5 = m.G0
	b = c5 - 144
	m.G0 = b
	aZ = l2 + 16
	if l1 != 0 {
		goto x
	}
	Z = 8637704
y:
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(Z)+4)))
	if e6<<32 != -489626271744 {
		goto z
	}
	if l1 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 144
	m.StepsLeft = c
	return aY
x:
	Z = aZ
	goto y
z:
	aa = 0
	m.StepsLeft = c - 1
	ab = Fn6416(m, l0, 1, Z, 25355324)
	a = m.M
	c = m.StepsLeft
	if ab == aa {
		aY = aa
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
	aY = aa
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3
	aY = c2
	goto g
n:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25954168
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 343597383688
	ad = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 | 1
	a2 = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(a2)
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a3&64 != 0 {
		goto B
	}
	B = c8
C:
	ae = b + 20
	d = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if a3&1024 != 0 {
		goto D
	}
	if d == 0 {
		goto a
	}
	az = d + 3
	dL = base.B2i32(uint32(d) <= uint32(az))
	if uint32(d) <= uint32(az) {
		goto E
	}
	bN = 0
F:
	if B != 0 {
		goto G
	}
	h = 2
H:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	bP = 65535
	aA = base.B2i32(uint32((bO-58)&bP) < 65526) & base.B2i32(uint32((bO&65503-91)&bP) < 65510)
	if aA != 0 {
		goto I
	}
	aB = bN
J:
	bQ = aA | dL
	bR = base.B2i32(aA == 0)
	if uint32(bR) < uint32(d) {
		goto K
	}
	o = aB
	bY = bQ
L:
	if bY&1 == 0 {
		goto o
	}
	if o == d {
		goto a
	}
	m.StepsLeft = c - 1
	dR = Fn5134(m, b+16)
	a = m.M
	c = m.StepsLeft
	if dR == 0 {
		goto M
	}
	if uint32(o) <= 1073741822 {
		goto N
	}
O:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z != 0 {
		goto P
	}
Q:
	g = 0
b:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch e3 - 1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
e:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	c2 = g
	c3 = e5
	c4 = e4
	goto m
A:
	L = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if c6&16 != 0 {
		goto T
	}
	m.StepsLeft = c - 1
	ac = Fn5955(m, L, l0)
	a = m.M
	c = m.StepsLeft
	a0 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ac
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a1
	if ac != 0 {
		A = ac
		goto n
	}
	c2 = 0
	c3 = a1
	c4 = a0
	goto m
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l0 + 24
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	A = L
	goto n
B:
	B = A + a2
	goto C
o:
	if l0 != 0 {
		goto U
	}
V:
	g = 0
	goto b
W:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if cT == cU {
		goto X
	}
	if 1073741823 <= uint32(cT-cU) {
		goto Y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eY == 1 {
		goto Z
	}
	m.StepsLeft = c - 1
	e0 = Fn5138(m, b+16, cX, 0)
	a = m.M
	c = m.StepsLeft
	aX = e0
aa:
	if aX == 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aX) | -489626271744
ac:
	g = 1
	goto b
p:
	if base.B2i32(J == 0)|base.B2i32(uint32(d) <= uint32(J)) != 0 {
		goto a
	}
	aT = J + j
	v = d - J
	eR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eR == 1 {
		goto ad
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cO = aU + v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cO
	if uint32(cO) < uint32(aU) {
		goto W
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cP != 0 {
		goto ae
	}
	cQ = 2
af:
	cR = aU<<1 + cQ
	if uint32(v) <= 15 {
		goto ag
	}
	m.StepsLeft = c - 1
	Fn316(m, aT, v, cR, v)
	a = m.M
	c = m.StepsLeft
	goto a
D:
	if d == 0 {
		goto a
	}
	af = d + 3
	c9 = base.B2i32(uint32(d) <= uint32(af))
	if uint32(d) <= uint32(af) {
		goto ah
	}
	a4 = 0
ai:
	if B != 0 {
		goto aj
	}
	j = 1
ak:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	a6 = 255
	ag = base.B2i32(uint32((a5-58)&a6) < 246) & base.B2i32(uint32((a5&223-91)&a6) < 230)
	if ag != 0 {
		goto al
	}
	ah = a4
am:
	a7 = ag | c9
	ai = base.B2i32(ag == 0)
	if uint32(ai) < uint32(d) {
		goto an
	}
	k = ah
	be = a7
ao:
	if be&1 == 0 {
		goto o
	}
	if k == d {
		goto a
	}
	bf = 0
	if uint32(k) <= 1073741822 {
		goto ap
	}
aq:
	if l0 != 0 {
		goto ar
	}
as:
	g = bf
	goto b
ah:
	a4 = af
	goto ai
aj:
	j = B
	goto ak
al:
	ah = d
	goto am
an:
	aj = ai + j
	p = ah
	a8 = d - ai
	C = a7
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if ak < 0 {
		goto au
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(ak)+uint32(_consts[20]))))
	if a9 == 0 {
		D = p
		E = C
		goto h
	}
	if a9 < 0 {
		goto q
	}
	ba = p + 1
	D = ba
	E = base.B2i32(ba != 0) & C
h:
	bc = 1
	bd = a8 - bc
	if bd != 0 {
		aj = aj + bc
		p = D
		a8 = bd
		C = E
		goto at
	}
	k = D
	be = E
	goto ao
q:
	al = p + 3
	da = base.B2i32(uint32(p) <= uint32(al))
	if uint32(p) <= uint32(al) {
		goto av
	}
	bb = 0
aw:
	D = bb
	E = da & C
	goto h
au:
	if ak != -96 {
		D = p
		E = C
		goto h
	}
	goto q
av:
	bb = al
	goto aw
ax:
	if k != 0 {
		goto ay
	}
az:
	if uint32(am) < uint32(k) {
		goto aA
	}
	an = am
aB:
	if uint32(an) < 81 {
		goto r
	}
	m.StepsLeft = c - 1
	de = Fn1105(m, ae, an-8)
	a = m.M
	c = m.StepsLeft
	if de != 0 {
		goto r
	}
	g = bf
	goto b
ap:
	am = k + 8
	db = base.B2i32(uint32(am) < uint32(k))
	if db == 0 {
		goto ax
	}
	goto aq
ar:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dc + bg
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	c = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dd - bg
	goto as
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	goto az
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 10 <= uint32((N-48)&255) {
		goto aC
	}
aD:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	df = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if df == 1 {
		goto aE
	}
	dh = 92
	*(*uint16)(unsafe.Add(a, uint32(bi+bh<<1))) = uint16(dh)
aF:
	di = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bj = 1
	ao = di + bj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dj == bj {
		goto aG
	}
	dl = 120
	*(*uint16)(unsafe.Add(a, uint32(bk+ao<<1))) = uint16(dl)
aH:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bl = 1
	ap = dm + bl
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>4))+uint32(_consts[21]))))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dn == bl {
		goto aI
	}
	*(*uint16)(unsafe.Add(a, uint32(bn+ap<<1))) = uint16(bm)
aJ:
	do = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bo = 1
	aq = do + bo
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N&15)+uint32(_consts[21]))))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dp == bo {
		goto aK
	}
	*(*uint16)(unsafe.Add(a, uint32(bq+aq<<1))) = uint16(bp)
aL:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dq + br
	O = br
aM:
	if uint32(d) <= uint32(O) {
		J = 1
		goto p
	}
	w = O
	x = O
aN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = x + j
	P = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	bt = base.I32_extend8_s(P)
	if bt < 0 {
		goto aO
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[20]))))
	if bu == 0 {
		T = w
		goto s
	}
	Q = bu
aP:
	if uint32(x) <= uint32(w) {
		goto i
	}
	ar = w + j
	q = x - w
	dr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dr == 1 {
		goto aQ
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bv = as + q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	if uint32(bv) < uint32(as) {
		goto aR
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bw != 0 {
		goto aS
	}
	bx = 2
aT:
	by = as<<1 + bx
	if uint32(q) <= 15 {
		goto aU
	}
	m.StepsLeft = c - 1
	Fn316(m, ar, q, by, q)
	a = m.M
	c = m.StepsLeft
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if 0 <= base.I32_extend8_s(Q) {
		goto aV
	}
	if bA == 1 {
		goto aW
	}
	dB = 92
	*(*uint16)(unsafe.Add(a, uint32(S+R<<1))) = uint16(dB)
aX:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = 1
	aw = dC + bD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dD == bD {
		goto aY
	}
	dF = 120
	*(*uint16)(unsafe.Add(a, uint32(bE+aw<<1))) = uint16(dF)
aZ:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bF = 1
	ax = dG + bF
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>4))+uint32(_consts[21]))))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dH == bF {
		goto a0
	}
	*(*uint16)(unsafe.Add(a, uint32(bH+ax<<1))) = uint16(bG)
a1:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bI = 1
	ay = dI + bI
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(P&15)+uint32(_consts[21]))))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dJ == bI {
		goto a2
	}
	*(*uint16)(unsafe.Add(a, uint32(bK+ay<<1))) = uint16(bJ)
j:
	bL = 1
	dK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dK + bL
	T = x + bL
s:
	bM = x + 1
	if bM != d {
		w = T
		x = bM
		goto aN
	}
	J = T
	goto p
aA:
	an = 0
	goto aB
aC:
	if 25 < uint32((N&223-65)&255) {
		O = 0
		goto aM
	}
	goto aD
aE:
	dg = 92
	*(*uint8)(unsafe.Add(a, uint32(bh+bi))) = uint8(dg)
	goto aF
aG:
	dk = 120
	*(*uint8)(unsafe.Add(a, uint32(ao+bk))) = uint8(dk)
	goto aH
aI:
	*(*uint8)(unsafe.Add(a, uint32(ap+bn))) = uint8(bm)
	goto aJ
aK:
	*(*uint8)(unsafe.Add(a, uint32(aq+bq))) = uint8(bp)
	goto aL
a3:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	goto a3
aO:
	if bt == -96 {
		Q = 255
		goto aP
	}
	T = w
	goto s
aQ:
	if q != 0 {
		goto a4
	}
a5:
	du = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = du + q
	goto i
a4:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, ds+dt, ar, q)
	goto a5
aS:
	bx = bw
	goto aT
aU:
	at = ar
	au = by
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(dv)
	bz = at + 1
	if uint32(bz) < uint32(bs) {
		at = bz
		au = au + 2
		goto a6
	}
	goto i
aV:
	if bA == 1 {
		goto a7
	}
	dx = 92
	*(*uint16)(unsafe.Add(a, uint32(S+R<<1))) = uint16(dx)
a8:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = 1
	av = dy + bB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	bC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dz == bB {
		goto a9
	}
	*(*uint16)(unsafe.Add(a, uint32(bC+av<<1))) = uint16(Q)
	goto j
a7:
	dw = 92
	*(*uint8)(unsafe.Add(a, uint32(R+S))) = uint8(dw)
	goto a8
a9:
	*(*uint8)(unsafe.Add(a, uint32(av+bC))) = uint8(Q)
	goto j
aW:
	dA = 92
	*(*uint8)(unsafe.Add(a, uint32(R+S))) = uint8(dA)
	goto aX
aY:
	dE = 120
	*(*uint8)(unsafe.Add(a, uint32(aw+bE))) = uint8(dE)
	goto aZ
a0:
	*(*uint8)(unsafe.Add(a, uint32(ax+bH))) = uint8(bG)
	goto a1
a2:
	*(*uint8)(unsafe.Add(a, uint32(ay+bK))) = uint8(bJ)
	goto j
E:
	bN = az
	goto F
G:
	h = B
	goto H
I:
	aB = d
	goto J
K:
	l = bR
	f = aB
	r = bQ
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h+l<<1))))
	if 128 <= uint32(n) {
		goto bb
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))))
	if bT == 0 {
		y = l
		s = f
		t = r
		goto c
	}
	if bT < 0 {
		goto k
	}
	bU = f + 1
	y = l
	s = bU
	t = base.B2i32(bU != 0) & r
c:
	bX = y + 1
	if uint32(bX) < uint32(d) {
		l = bX
		f = s
		r = t
		goto ba
	}
	o = s
	bY = t
	goto L
k:
	aE = f + 3
	dQ = base.B2i32(uint32(f) <= uint32(aE))
	if uint32(f) <= uint32(aE) {
		goto bc
	}
	bW = 0
bd:
	y = l
	s = bW
	t = dQ & r
	goto c
be:
	aD = f + 5
	dP = base.B2i32(uint32(f) <= uint32(aD))
	if uint32(f) <= uint32(aD) {
		goto bf
	}
	bV = 0
bg:
	y = l
	s = bV
	t = dP & r
	goto c
bb:
	if n&64512 != 55296 {
		goto t
	}
	aC = l + 1
	if uint32(d) <= uint32(aC) {
		goto t
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(h+aC<<1))))
	if dM&64512 == 56320 {
		y = aC
		s = f
		t = r
		goto c
	}
t:
	if n == 160 {
		goto k
	}
	if n&63488 != 55296 {
		goto bh
	}
bi:
	if 255 < uint32(n) {
		goto be
	}
	goto k
bh:
	bS = 6
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(bS)%32)))+uint32(_consts[22]))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(n&63|dN<<(uint(bS)%32))+uint32(_consts[23]))))
	if dO != 1 {
		y = l
		s = f
		t = r
		goto c
	}
	goto bi
bf:
	bV = aD
	goto bg
bc:
	bW = aE
	goto bd
M:
	g = 0
	goto b
bj:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(dW) < uint32(o) {
		goto bk
	}
bl:
	if uint32(aF) < uint32(o) {
		goto bm
	}
	F = aF
bn:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dX == 1 {
		goto bo
	}
	if uint32(F) <= uint32(b0) {
		goto f
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	d1 = Fn1106(m, ae, F-d0)
	a = m.M
	c = m.StepsLeft
	if d1 != 0 {
		goto f
	}
	g = 0
	goto b
N:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	aF = o + dS
	dT = base.B2i32(uint32(aF) < uint32(o))
	if dT == 0 {
		goto bj
	}
	goto O
P:
	dU = *(*int32)(unsafe.Add(a, uint32(z)+160))
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = dU + bZ
	m.StepsLeft = c - 1
	Fn1069(m, z, 129, 0)
	a = m.M
	c = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(z)+160))
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = dV - bZ
	goto Q
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	goto bl
bm:
	F = 0
	goto bn
f:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if 10 <= uint32((U-48)&65535) {
		goto bp
	}
bq:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d2 == 1 {
		goto br
	}
	d4 = 92
	*(*uint16)(unsafe.Add(a, uint32(b2+b1<<1))) = uint16(d4)
bs:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b3 = 1
	aG = d5 + b3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d6 == b3 {
		goto bt
	}
	d8 = 120
	*(*uint16)(unsafe.Add(a, uint32(b4+aG<<1))) = uint16(d8)
bu:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b5 = 1
	aH = d9 + b5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>4)&15)+uint32(_consts[21]))))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ea == b5 {
		goto bv
	}
	*(*uint16)(unsafe.Add(a, uint32(b7+aH<<1))) = uint16(b6)
bw:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b8 = 1
	aI = eb + b8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(U&15)+uint32(_consts[21]))))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ec == b8 {
		goto bx
	}
	*(*uint16)(unsafe.Add(a, uint32(ca+aI<<1))) = uint16(b9)
by:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ed + cb
	V = cb
bz:
	if uint32(V) < uint32(d) {
		goto bA
	}
	I = 1
bB:
	if base.B2i32(I == 0)|base.B2i32(uint32(d) <= uint32(I)) != 0 {
		goto a
	}
	cL = d - I
	cM = cL << 1
	if cM != 0 {
		goto bC
	}
bD:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eQ + cL
	goto a
bo:
	if uint32(F) <= uint32(b0) {
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	dZ = Fn1105(m, ae, F-dY)
	a = m.M
	c = m.StepsLeft
	if dZ != 0 {
		goto f
	}
	g = 0
	goto b
bp:
	if 25 < uint32((U&65503-65)&65535) {
		V = 0
		goto bz
	}
	goto bq
br:
	d3 = 92
	*(*uint8)(unsafe.Add(a, uint32(b1+b2))) = uint8(d3)
	goto bs
bt:
	d7 = 120
	*(*uint8)(unsafe.Add(a, uint32(aG+b4))) = uint8(d7)
	goto bu
bv:
	*(*uint8)(unsafe.Add(a, uint32(aH+b7))) = uint8(b6)
	goto bw
bx:
	*(*uint8)(unsafe.Add(a, uint32(aI+ca))) = uint8(b9)
	goto by
bA:
	i = V
	u = V
bE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(h+i<<1))))
	if 128 <= uint32(e) {
		goto bF
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))))
	if ce == 0 {
		Y = i
		H = u
		goto l
	}
	G = ce
u:
	if uint32(u) < uint32(i) {
		goto bG
	}
bH:
	if 0 <= base.I32_extend8_s(G) {
		goto bI
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(e) <= 255 {
		goto bJ
	}
	if cm == 1 {
		goto bK
	}
	eA = 92
	*(*uint16)(unsafe.Add(a, uint32(X+W<<1))) = uint16(eA)
bL:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cv = 1
	aO = eB + cv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	cw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eC == cv {
		goto bM
	}
	eE = 117
	*(*uint16)(unsafe.Add(a, uint32(cw+aO<<1))) = uint16(eE)
bN:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cx = 1
	aP = eF + cx
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>12))+uint32(_consts[21]))))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eG == cx {
		goto bO
	}
	*(*uint16)(unsafe.Add(a, uint32(cz+aP<<1))) = uint16(cy)
bP:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cA = 1
	aQ = eH + cA
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>8)&15)+uint32(_consts[21]))))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eI == cA {
		goto bQ
	}
	*(*uint16)(unsafe.Add(a, uint32(cC+aQ<<1))) = uint16(cB)
bR:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cD = 1
	aR = eJ + cD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&15)+uint32(_consts[21]))))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eK == cD {
		goto bS
	}
	*(*uint16)(unsafe.Add(a, uint32(cF+aR<<1))) = uint16(cE)
bT:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cG = 1
	aS = eL + cG
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[21]))))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eM == cG {
		goto bU
	}
	*(*uint16)(unsafe.Add(a, uint32(cI+aS<<1))) = uint16(cH)
d:
	cJ = 1
	eN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eN + cJ
	Y = i
	H = i + cJ
l:
	cK = Y + 1
	if uint32(cK) < uint32(d) {
		i = cK
		u = H
		goto bE
	}
	I = H
	goto bB
bF:
	if e&64512 != 55296 {
		goto v
	}
	aJ = i + 1
	if uint32(d) <= uint32(aJ) {
		goto v
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(h+aJ<<1))))
	if ee&64512 == 56320 {
		Y = aJ
		H = u
		goto l
	}
v:
	cc = 255
	if base.B2i32(e == 160)|base.B2i32(e&63488 == 55296) != 0 {
		G = cc
		goto u
	}
	cd = 6
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(cd)%32)))+uint32(_consts[22]))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(e&63|ef<<(uint(cd)%32))+uint32(_consts[23]))))
	if eg == 1 {
		G = cc
		goto u
	}
	Y = i
	H = u
	goto l
bG:
	cf = i - u
	cg = cf << 1
	if cg != 0 {
		goto bV
	}
bW:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ej + cf
	goto bH
bV:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ch = 1
	base.MemoryCopy(m, eh+ei<<(uint(ch)%32), h+u<<(uint(ch)%32), cg)
	goto bW
bI:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ek == 1 {
		goto bX
	}
	em = 92
	*(*uint16)(unsafe.Add(a, uint32(cj+ci<<1))) = uint16(em)
bY:
	en = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ck = 1
	aK = en + ck
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	cl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eo == ck {
		goto bZ
	}
	*(*uint16)(unsafe.Add(a, uint32(cl+aK<<1))) = uint16(G)
	goto d
bX:
	el = 92
	*(*uint8)(unsafe.Add(a, uint32(cj+ci))) = uint8(el)
	goto bY
bZ:
	*(*uint8)(unsafe.Add(a, uint32(cl+aK))) = uint8(G)
	goto d
bJ:
	if cm == 1 {
		goto b0
	}
	eq = 92
	*(*uint16)(unsafe.Add(a, uint32(X+W<<1))) = uint16(eq)
b1:
	er = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cn = 1
	aL = er + cn
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	co = *(*int32)(unsafe.Add(a, uint32(b)+28))
	es = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if es == cn {
		goto b2
	}
	eu = 120
	*(*uint16)(unsafe.Add(a, uint32(co+aL<<1))) = uint16(eu)
b3:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cp = 1
	aM = ev + cp
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[21]))))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ew == cp {
		goto b4
	}
	*(*uint16)(unsafe.Add(a, uint32(cr+aM<<1))) = uint16(cq)
b5:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cs = 1
	aN = ex + cs
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[21]))))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ey == cs {
		goto b6
	}
	*(*uint16)(unsafe.Add(a, uint32(cu+aN<<1))) = uint16(ct)
	goto d
b0:
	ep = 92
	*(*uint8)(unsafe.Add(a, uint32(W+X))) = uint8(ep)
	goto b1
b2:
	et = 120
	*(*uint8)(unsafe.Add(a, uint32(aL+co))) = uint8(et)
	goto b3
b4:
	*(*uint8)(unsafe.Add(a, uint32(aM+cr))) = uint8(cq)
	goto b5
b6:
	*(*uint8)(unsafe.Add(a, uint32(aN+cu))) = uint8(ct)
	goto d
bK:
	ez = 92
	*(*uint8)(unsafe.Add(a, uint32(W+X))) = uint8(ez)
	goto bL
bM:
	eD = 117
	*(*uint8)(unsafe.Add(a, uint32(aO+cw))) = uint8(eD)
	goto bN
bO:
	*(*uint8)(unsafe.Add(a, uint32(aP+cz))) = uint8(cy)
	goto bP
bQ:
	*(*uint8)(unsafe.Add(a, uint32(aQ+cC))) = uint8(cB)
	goto bR
bS:
	*(*uint8)(unsafe.Add(a, uint32(aR+cF))) = uint8(cE)
	goto bT
bU:
	*(*uint8)(unsafe.Add(a, uint32(aS+cI))) = uint8(cH)
	goto d
bC:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cN = 1
	base.MemoryCopy(m, eO+eP<<(uint(cN)%32), h+I<<(uint(cN)%32), cM)
	goto bD
ad:
	if v != 0 {
		goto b7
	}
b8:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eU + v
	goto a
b7:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, eS+eT, aT, v)
	goto b8
ae:
	cQ = cP
	goto af
ag:
	aV = aT
	aW = cR
b9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(eV)
	cS = aV + 1
	if uint32(cS) < uint32(d+j) {
		aV = cS
		aW = aW + 2
		goto b9
	}
	goto a
X:
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+140)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = e7 | -489626271744
	goto ac
Y:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(K)+160))
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(K)+160)) = eW + cV
	cW = 0
	m.StepsLeft = c - 1
	Fn11038(m, K, 129, cW, cV)
	a = m.M
	c = m.StepsLeft
	eX = *(*int32)(unsafe.Add(a, uint32(K)+160))
	*(*int32)(unsafe.Add(a, uint32(K)+160)) = eX - 1
	g = cW
	goto b
Z:
	m.StepsLeft = c - 1
	eZ = Fn5137(m, b+16, cX, 0)
	a = m.M
	c = m.StepsLeft
	aX = eZ
	goto aa
ab:
	g = 0
	goto b
U:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e1 + cY
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	c = m.StepsLeft
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e2 - cY
	goto V
w:
	m.StepsLeft = c - 1
	Fn1062(m, c1)
	a = m.M
	c = m.StepsLeft
	goto e
S:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c0 == ad {
		goto e
	}
	c1 = c0
	goto w
R:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cZ != ad {
		c1 = cZ
		goto w
	}
	goto e
	goto e
}
func Fn2351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, fm, bw, o, af, fn, e, fo, fp, fq, fr, fs, ft, fu, fv, bx int32
	var fw, by, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, p, ag int32
	var fJ, fK, c, S, fL, fM, ah, bz, bA, bB, d, bC, fN, bD, fO, bE int32
	var bF, fP, bG, H, bH, bI, bJ, bK, bL, T, bM, ai, bN, g, I, fQ int32
	var fR, bO, fS, fT, fU, fV, fW, fX, fY, bP, fZ, bQ, bR, bS, f0, f1 int32
	var bT, f2, bU, bV, aj, ak, f3, q, f4, bW, al, bX, bY, bZ, am, f5 int32
	var f6, b0, f7, f8, b1, f9, ga, gb, gc, b2, an, gd, ge, gf, b3, gg int32
	var ao, gh, gi, gj, b4, gk, gl, b5, b6, b7, ap, aq, b8, b9, ca, cb int32
	var ar, as, cc, cd, U, gm, ce, at, cf, h, J, gn, gp, cg, gq, gr int32
	var gs, gt, gu, gv, gw, ch, gx, ci, cj, ck, gy, gz, cl, gA, cm, cn int32
	var au, av, gB, r, gC, co, aw, cp, cq, cr, ax, gD, gE, cs, gF, gG int32
	var ct, gH, gI, gJ, gK, cu, ay, gL, gM, gN, cv, gO, az, gP, gQ, gR int32
	var cw, gS, cx, aA, aB, gT, i, K, gU, gV, cy, gW, gX, gY, gZ, g0 int32
	var g1, g2, cz, g3, cA, cB, cC, g4, g5, cD, g6, cE, cF, aC, aD, g7 int32
	var s, g8, cG, aE, cH, cI, cJ, aF, g9, ha, cK, hb, hc, cL, hd, he int32
	var hf, hg, cM, aG, hh, hi, hj, cN, z, hk, hl, cO, hm, hn, V, cP int32
	var ho, cQ, cR, hp, aH, hq, hr, hs, G, ht, cS, hu, cT, hv, cU, hw int32
	var cV, cW, hx, cX, t, cY, cZ, c0, aI, c1, c2, c3, j, L, hy, hz int32
	var c4, hA, hB, hC, hD, hE, hF, hG, c5, hH, c6, c7, c8, hI, hJ, c9 int32
	var hK, da, db, aJ, aK, hL, u, hM, dc, aL, dd, de, df, aM, hN, hO int32
	var dg, hP, hQ, dh, hR, hS, hT, hU, di, aN, hV, hW, hX, dj, hY, aO int32
	var hZ, h0, h1, dk, h2, h3, dl, dm, aP, dn, aQ, do, dp, aR, dq, dr int32
	var aS, ds, h4, dt, du, k, N, h5, h6, dv, h7, h8, h9, ia, ib, ic int32
	var id, dw, ie, dx, dy, dz, ig, ih, dA, ii, dB, dC, aT, aU, ij, v int32
	var ik, dD, aV, dE, dF, dG, aW, il, im, dH, in, io, dI, ip, iq, ir int32
	var is, dJ, aX, it, iu, iv, dK, iw, aY, ix, iy, iz, dL, iA, f, dM int32
	var dN, dO, dP, W, dQ, aZ, dR, l, O, iB, iC, dS, iD, iE, iF, iG int32
	var iH, iI, iJ, dT, iK, dU, dV, dW, iL, iM, dX, iN, dY, dZ, a0, a1 int32
	var iO, w, iP, d0, a2, d1, d2, d3, a3, iQ, iR, d4, iS, iT, d5, iU int32
	var iV, iW, iX, d6, a4, iY, iZ, i0, d7, i1, a5, i2, i3, i4, d8, i5 int32
	var i6, d9, ea, eb, a6, a7, ec, ed, ee, ef, a8, a9, eg, eh, X, i7 int32
	var ei, ba, ej, n, P, i8, i9, ek, ja, jb, jc, jd, je, jf, jg, el int32
	var jh, em, en, eo, ji, jj, ep, jk, eq, er, bb, bc, jl, x, jm, es int32
	var bd, et, eu, ev, be, jn, jo, ew, jp, jq, ex, jr, js, jt, ju, ey int32
	var bf, jv, jw, jx, ez, jy, bg, jz, jA, jB, eA, jC, eB, eC, jD, Y int32
	var jE, Z, jF, eD, eE, eF, eG, eH, aa, eI, eJ, ab, eK, jG, eL, bh int32
	var eM, eN, eO, bi, eP, bj, bk, eQ, jH, eR, jI, eS, eT, jJ, jK, eU int32
	var eV, jL, bl, eW, eX, jM, eY, eZ, e0, e1, e2, ac, e3, e4, e5, bm int32
	var e6, e7, e8, bn, e9, bo, bp, fa, jN, fb, A, B, C, fc, jO, D int32
	var jP, jQ, fd, jR, jS, fe, jT, bq, jU, E, jV, jW, jX, jY, ff, fg int32
	var br, bs, fh, Q, bt, jZ, j0 int32
	var fi, bu, j1, y, F, j2, j3, j4, j5, j6, ad, fj, bv, j7, fk, j8 int64
	var j9, ka, kb, ae, kc, fl int64
	_, _, _, _, _, _, _ = gd, gL, hh, hV, it, iY, jv
	R = 0
	fm = m.G0
	bw = 16
	o = fm - bw
	m.G0 = o
	if l1 != 0 {
		goto I
	}
	af = 8637704
J:
	fi = *(*int64)(unsafe.Add(a, uint32(af)))
	if fi&-4294967296 == -489626271744 {
		goto K
	}
	fn = m.G0
	e = fn - 16
	m.G0 = e
	bu = *(*int64)(unsafe.Add(a, uint32(af)))
	if bu&-4294967296 == -498216206336 {
		goto L
	}
	y = bu
M:
	F = y & -4294967296
	if F != -541165879296 {
		goto N
	}
	m.StepsLeft = b - 1
	fs = Fn1778(m, l0, base.I32_wrap_i64(y), 0)
	a = m.M
	b = m.StepsLeft
	p = fs
a:
	m.G0 = e + 16
	ag = p
O:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l0 + 24
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fJ
	if ag == 0 {
		Q = o
		bt = R
		goto o
	}
	fK = m.G0
	c = fK - 48
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(o+12)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if fL&8 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	ah = Fn6706(m, l0, S)
	a = m.M
	b = m.StepsLeft
	bz = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bA
	if ah != 0 {
		bB = ah
		goto p
	}
	ff = bA
	fg = bz
	br = R
	bs = o
	fh = R
Q:
	*(*int32)(unsafe.Add(a, uint32(fg))) = ff
	m.G0 = c + 48
	if br == 0 {
		Q = bs
		bt = fh
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(br) | -485331304448
	Q = bs
	bt = 1
o:
	jZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j0
	m.G0 = Q + 16
	m.StepsLeft = b
	return bt
I:
	af = l2 + bw
	goto J
K:
	ag = base.I32_wrap_i64(fi)
	goto O
R:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[19])))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+1300))
	p = fI
	goto a
S:
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	fF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF
	p = 0
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fo
	m.StepsLeft = b - 1
	fp = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if fp == 0 {
		goto S
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(e)))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fr
	y = j1
	goto M
T:
	if uint64(y) <= 18446743528248705023 {
		goto U
	}
	if F <= -493921239041 {
		goto V
	}
	if F != -493921239040 {
		goto W
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(y)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fx
	m.StepsLeft = b - 1
	fy = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	fz = *(*int32)(unsafe.Add(a, uint32(e)))
	fA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	p = fy
	goto a
N:
	if F != -489626271744 {
		goto T
	}
	p = base.I32_wrap_i64(y)
	goto a
U:
	m.StepsLeft = b - 1
	ft = Fn1790(m, l0, base.F64_reinterpret_i64(y), 10)
	a = m.M
	b = m.StepsLeft
	p = ft
	goto a
q:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[19])))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+2112))
	p = fD
	goto a
V:
	if F == -532575944704 {
		goto R
	}
	if F != -515396075520 {
		goto q
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[19])))
	if base.I32_wrap_i64(y) != 0 {
		goto X
	}
	bx = 544
Y:
	fw = *(*int32)(unsafe.Add(a, uint32(fv+bx)))
	p = fw
	goto a
X:
	bx = 1876
	goto Y
W:
	if F != -485331304448 {
		goto q
	}
	by = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, by)
	a = m.M
	b = m.StepsLeft
	p = by
	goto a
p:
	m.StepsLeft = b - 1
	Fn3402(m, l0, bB)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + bC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fN
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fO = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = 192
	if fO&bE == bE {
		goto Z
	}
	bF = 20
aa:
	fP = *(*int32)(unsafe.Add(a, uint32(bD+bF)))
	bG = fP * -1640531527
	if uint32(bG) <= 1 {
		goto ab
	}
	H = bG & -2
ac:
	bH = d + 7272
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if bI == 0 {
		goto ad
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	bK = int32(uint32(H) >> (uint(bJ) % 32))
	bL = 2
	T = bI + bK<<(uint(bL)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	bM = 32 - bJ
	ai = T + int32(1)<<(uint(bM)%32)<<(uint(bL)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ai
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if bN == 0 {
		goto ae
	}
	if H == bN&-2 {
		goto af
	}
	b5 = bM
ag:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(b6)
	b7 = -1
	ap = T
	aq = 1
	b8 = b6
	b9 = bK
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = c + 32
	if b8 != 0 {
		ar = ca
		as = 1
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cb == 1 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cb | 1
	ar = c + 40
	as = 0
r:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	cd = (aq + b9) & int32(int64(b7<<(uint(b5)%32))^int64(b7))
	U = cc + cd<<2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	if cc != 0 {
		goto aj
	}
	ce = 0
ak:
	at = U + ce<<2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if cf != 0 {
		goto al
	}
	cx = ar
am:
	j5 = *(*int64)(unsafe.Add(a, uint32(cx)))
	ad = j5
s:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fj = *(*int64)(unsafe.Add(a, uint32(aA)+4048))
	aB = base.I32_wrap_i64(ad)
	if aB == 0 {
		V = aA
		bv = fj
		goto l
	}
	gT = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>32)))))
	if uint32(gT) < 2 {
		V = aA
		bv = fj
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	if i == 0 {
		goto e
	}
	K = i & -1048576
	gU = *(*int32)(unsafe.Add(a, uint32(K)))
	if gU == 0 {
		goto an
	}
	gV = *(*int32)(unsafe.Add(a, uint32(i-8)))
	cy = gV & -4
ao:
	gW = *(*int32)(unsafe.Add(a, uint32(cy)))
	gX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gW)+8))))
	if gX != 0 {
		goto ap
	}
	cz = K - -64
	g3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cz+int32(uint32(i)>>6)&16380-256)))))
	cA = int32(uint32(i) >> 3)
	if int32(uint32(g3)>>(uint(cA)%32))&1 != 0 {
		goto e
	}
	cB = 1
	cC = cA&131071 + cB
	g4 = 0
	g5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cz+int32(uint32(cC)>>3)&32764-256)))))
	if int32(uint32(g5)>>(uint(cC)%32))&cB == g4 {
		goto e
	}
	cD = 7
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	cE = *(*int32)(unsafe.Add(a, uint32(g6<<2)+uint32(_consts[18])))
	if uint32(cD) <= uint32(cE) {
		goto aq
	}
	cF = cE
ar:
	aC = i | cF
	aD = 0
	g7 = m.G0
	s = g7 - 16
	m.G0 = s
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(aD)
	g8 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(g8+172)))
	if cG != 0 {
		goto as
	}
	cJ = aD
at:
	aF = aC & -1048576
	g9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if g9 == 0 {
		goto au
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aC&-8-8)))
	cK = ha & -4
av:
	hb = *(*int32)(unsafe.Add(a, uint32(cK)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	if hc != 1 {
		goto aw
	}
	cM = cJ
ax:
	if cM == 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aG == 0 {
		goto t
	}
	hh = 8
	hi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	hj = hi - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aG)+8)), uint32(hj))
t:
	m.G0 = s + 16
e:
	z = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	hk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if hk != -1 {
		goto ay
	}
	cO = *(*int32)(unsafe.Add(a, uint32(z&-1048576)+32))
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if cO == hm {
		E = z
		goto c
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+16)))
	if hn != 1 {
		fe = z
		goto u
	}
	bq = z
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bq
	m.StepsLeft = b - 1
	jU = Fn6029(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	E = jU
c:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ff = jY
	fg = jX
	br = E
	bs = o
	fh = R
	goto Q
P:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 24
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fM
	bB = S
	goto p
Z:
	bF = bC
	goto aa
ab:
	H = -2
	goto ac
m:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	E = cS
	goto c
u:
	jT = *(*int32)(unsafe.Add(a, uint32(fe)))
	bq = jT
	goto v
l:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ho = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = 192
	if ho&cQ == cQ {
		goto az
	}
	cR = 20
aA:
	hp = *(*int32)(unsafe.Add(a, uint32(cP+cR)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	hq = *(*int32)(unsafe.Add(a, uint32(V)+944))
	if hq != 0 {
		goto aB
	}
	eC = 0
	jD = m.G0
	Y = jD - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = eC
	*(*int32)(unsafe.Add(a, uint32(Y))) = eC
	m.StepsLeft = b - 1
	jE = Fn10873(m, 8584077, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = jE
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	j2 = *(*int64)(unsafe.Add(a, uint32(d)+4048))
	V = d
	bv = j2
	goto l
ae:
	j3 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ad = j3
	goto s
aC:
	j6 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ad = j6
	goto s
af:
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	if g == 0 {
		goto f
	}
	I = g & -1048576
	fQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if fQ == 0 {
		goto aD
	}
	fR = *(*int32)(unsafe.Add(a, uint32(g-8)))
	bO = fR & -4
aE:
	fS = *(*int32)(unsafe.Add(a, uint32(bO)))
	fT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fS)+8))))
	if fT != 0 {
		goto aF
	}
	bP = I - -64
	fZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP+int32(uint32(g)>>6)&16380-256)))))
	bQ = int32(uint32(g) >> 3)
	if int32(uint32(fZ)>>(uint(bQ)%32))&1 != 0 {
		goto f
	}
	bR = 1
	bS = bQ&131071 + bR
	f0 = 0
	f1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP+int32(uint32(bS)>>3)&32764-256)))))
	if int32(uint32(f1)>>(uint(bS)%32))&bR == f0 {
		goto f
	}
	bT = 7
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(f2<<2)+uint32(_consts[18])))
	if uint32(bT) <= uint32(bU) {
		goto aG
	}
	bV = bU
aH:
	aj = g | bV
	ak = 0
	f3 = m.G0
	q = f3 - 16
	m.G0 = q
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(ak)
	f4 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(f4+172)))
	if bW != 0 {
		goto aI
	}
	bZ = ak
aJ:
	am = aj & -1048576
	f5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if f5 == 0 {
		goto aK
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aj&-8-8)))
	b0 = f6 & -4
aL:
	f7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	if f8 != 1 {
		goto aM
	}
	b2 = bZ
aN:
	if b2 == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if an == 0 {
		goto w
	}
	gd = 8
	ge = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)+8))))
	gf = ge - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(an)+8)), uint32(gf))
w:
	m.G0 = q + 16
f:
	gg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(ai)))
	gh = *(*int32)(unsafe.Add(a, uint32(ao)))
	gi = *(*int32)(unsafe.Add(a, uint32(ao&-1048576)+32))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+16)))
	if gj == 1 {
		goto aO
	}
	b4 = gh
aP:
	gk = *(*int32)(unsafe.Add(a, uint32(b4)))
	if gg == gk {
		goto aC
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	b5 = 32 - gl
	goto ag
aD:
	bO = I + 32
	goto aE
aF:
	fU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(fU)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto f
	}
	fV = *(*int32)(unsafe.Add(a, uint32(I)+32))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, fW, g, fY)
	a = m.M
	b = m.StepsLeft
	goto f
aG:
	bV = bT
	goto aH
aI:
	al = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = al
	if al != 0 {
		goto aQ
	}
aR:
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(bY)
	bZ = bY
	goto aJ
aQ:
	bX = 0
	m.StepsLeft = b - 1
	Fn1154(m, al, 8495374, bX, q+8, 31, bX)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	b3 = 0
	m.StepsLeft = b - 1
	Fn10874(m, b3, b3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	b0 = am + 32
	goto aL
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(b1)+3444))
	if f9 == 0 {
		goto aS
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b1)+3440))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.StepsLeft = b - 1
	Fn3524(m, gb, aj)
	a = m.M
	b = m.StepsLeft
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	b2 = gc
	goto aN
aO:
	b4 = ao
	goto aP
ai:
	j4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j4
	ar = ca
	as = 1
	goto r
aj:
	ce = int32(1) << (uint(32-gm) % 32)
	goto ak
x:
	ap = U
	aq = aq + 1
	b8 = as
	b9 = cd
	goto ah
al:
	if cf&-2 != H {
		goto x
	}
	h = *(*int32)(unsafe.Add(a, uint32(at)))
	if h == 0 {
		goto g
	}
	J = h & -1048576
	gn = *(*int32)(unsafe.Add(a, uint32(J)))
	if gn == 0 {
		goto aT
	}
	gp = *(*int32)(unsafe.Add(a, uint32(h-8)))
	cg = gp & -4
aU:
	gq = *(*int32)(unsafe.Add(a, uint32(cg)))
	gr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gq)+8))))
	if gr != 0 {
		goto aV
	}
	ch = J - -64
	gx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ch+int32(uint32(h)>>6)&16380-256)))))
	ci = int32(uint32(h) >> 3)
	if int32(uint32(gx)>>(uint(ci)%32))&1 != 0 {
		goto g
	}
	cj = 1
	ck = ci&131071 + cj
	gy = 0
	gz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ch+int32(uint32(ck)>>3)&32764-256)))))
	if int32(uint32(gz)>>(uint(ck)%32))&cj == gy {
		goto g
	}
	cl = 7
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(gA<<2)+uint32(_consts[18])))
	if uint32(cl) <= uint32(cm) {
		goto aW
	}
	cn = cm
aX:
	au = h | cn
	av = 0
	gB = m.G0
	r = gB - 16
	m.G0 = r
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(av)
	gC = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(gC+172)))
	if co != 0 {
		goto aY
	}
	cr = av
aZ:
	ax = au & -1048576
	gD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if gD == 0 {
		goto a0
	}
	gE = *(*int32)(unsafe.Add(a, uint32(au&-8-8)))
	cs = gE & -4
a1:
	gF = *(*int32)(unsafe.Add(a, uint32(cs)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	if gG != 1 {
		goto a2
	}
	cu = cr
a3:
	if cu == 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ay == 0 {
		goto y
	}
	gL = 8
	gM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)+8))))
	gN = gM - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ay)+8)), uint32(gN))
y:
	m.G0 = r + 16
g:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = *(*int32)(unsafe.Add(a, uint32(at)))
	gP = *(*int32)(unsafe.Add(a, uint32(az)))
	gQ = *(*int32)(unsafe.Add(a, uint32(az&-1048576)+32))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ)+16)))
	if gR == 1 {
		goto a4
	}
	cw = gP
a5:
	gS = *(*int32)(unsafe.Add(a, uint32(cw)))
	if gO != gS {
		goto x
	}
	cx = c + 40
	goto am
aT:
	cg = J + 32
	goto aU
aV:
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(gs)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto g
	}
	gt = *(*int32)(unsafe.Add(a, uint32(J)+32))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, gu, h, gw)
	a = m.M
	b = m.StepsLeft
	goto g
aW:
	cn = cl
	goto aX
aY:
	aw = *(*int32)(unsafe.Add(a, uint32(co)+76))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aw
	if aw != 0 {
		goto a6
	}
a7:
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(cq)
	cr = cq
	goto aZ
a6:
	cp = 0
	m.StepsLeft = b - 1
	Fn1154(m, aw, 8495374, cp, r+8, 31, cp)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	cv = 0
	m.StepsLeft = b - 1
	Fn10874(m, cv, cv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	cs = ax + 32
	goto a1
a2:
	ct = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(ct)+3444))
	if gH == 0 {
		goto a8
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ct)+3440))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	m.StepsLeft = b - 1
	Fn3524(m, gJ, au)
	a = m.M
	b = m.StepsLeft
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	cu = gK
	goto a3
a4:
	cw = az
	goto a5
an:
	cy = K + 32
	goto ao
ap:
	gY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(gY)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto e
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(K)+32))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, g0, i, g2)
	a = m.M
	b = m.StepsLeft
	goto e
aq:
	cF = cD
	goto ar
as:
	aE = *(*int32)(unsafe.Add(a, uint32(cG)+76))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aE
	if aE != 0 {
		goto a9
	}
ba:
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(cI)
	cJ = cI
	goto at
a9:
	cH = 0
	m.StepsLeft = b - 1
	Fn1154(m, aE, 8495374, cH, s+8, 31, cH)
	a = m.M
	b = m.StepsLeft
	goto ba
bb:
	cN = 0
	m.StepsLeft = b - 1
	Fn10874(m, cN, cN)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cK = aF + 32
	goto av
aw:
	cL = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(cL)+3444))
	if hd == 0 {
		goto bb
	}
	he = *(*int32)(unsafe.Add(a, uint32(cL)+3440))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	m.StepsLeft = b - 1
	Fn3524(m, hf, aC)
	a = m.M
	b = m.StepsLeft
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	cM = hg
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3403(m, l0, z)
	a = m.M
	b = m.StepsLeft
	hl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = hl
	goto c
az:
	cR = 28
	goto aA
z:
	jP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if jP != -1 {
		goto bc
	}
	fd = *(*int32)(unsafe.Add(a, uint32(D&-1048576)+32))
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if fd == jR {
		E = D
		goto c
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+16)))
	if jS == 1 {
		bq = D
		goto v
	}
	fe = D
	goto u
b:
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	fc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(A))) = fc
	jO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = jO + 1
	D = fc
	goto z
bd:
	if eK == 1 {
		goto be
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	eU = 32 - jK
	eV = int32(1) << (uint(eU) % 32)
	jL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if jL != 0 {
		goto bf
	}
	bl = 0
bg:
	if uint32(eT+jJ) < uint32(int32(uint32(bl*3)>>2)) {
		A = Z
		B = ab
		C = f
		goto b
	}
	eW = 2
	if uint32(eT) < uint32(int32(uint32(bl)>>(uint(eW)%32))) {
		goto bh
	}
	eX = eV
bi:
	m.StepsLeft = b - 1
	jM = Fn3768(m, bH, eX)
	a = m.M
	b = m.StepsLeft
	switch jM - 1 {
	case 0:
		goto bj
	case 1:
		goto m
	default:
		A = Z
		B = ab
		C = f
		goto b
	}
bk:
	eL = -1
	bh = 1
	eM = aa
	eN = eI
	eO = eG
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN | bi
	eP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	bj = int32(int64(eL<<(uint(eE)%32))^int64(eL)) & (bh + eO)
	bk = eP + bj<<2
	eQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(bi) < uint32(eQ) {
		bh = bh + bi
		eM = bk
		eN = eQ
		eO = bj
		goto bl
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	eR = 2
	A = eP + int32(1)<<(uint(32-jH)%32)<<(uint(eR)%32) + bj<<(uint(eR)%32)
	B = bk
	C = f
	goto b
bm:
	ab = base.I32_wrap_i64(int64(uint64(ae) >> 32))
	eK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(eK) < 2 {
		goto bd
	}
	jG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = jG
	goto z
A:
	m.StepsLeft = b - 1
	jF = Fn3768(m, bH, int32(1)<<(uint(32-base.I32_wrap_i64(fl)&255)%32))
	a = m.M
	b = m.StepsLeft
	if jF == 2 {
		goto m
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	eE = 32 - eD
	eF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	eG = int32(uint32(f) >> (uint(eD) % 32))
	eH = 2
	aa = eF + eG<<(uint(eH)%32)
	eI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(eH) <= uint32(eI) {
		goto bk
	}
	if eF != 0 {
		goto bn
	}
	eJ = 0
bo:
	A = aa + eJ<<2
	B = aa
	C = f
	goto b
n:
	Z = base.I32_wrap_i64(ae)
	if Z != 0 {
		goto bm
	}
	kc = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	fl = kc
	goto A
aB:
	hr = *(*int32)(unsafe.Add(a, uint32(V)+940))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = hs
	m.StepsLeft = b - 1
	G = Fn3396(m, l0, 38)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aH
	cS = 0
	if aH != 0 {
		goto br
	}
	cT = 0
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cT
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	if G == 0 {
		E = cS
		goto c
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j7 = *(*int64)(unsafe.Add(a, uint32(hv)+4048))
	if bv == j7 {
		f = H
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hw = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = 192
	if hw&cV == cV {
		goto bt
	}
	cW = 20
bu:
	hx = *(*int32)(unsafe.Add(a, uint32(cU+cW)))
	cX = hx * -1640531527
	if uint32(cX) <= 1 {
		goto bv
	}
	t = cX & -2
bw:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if cY == 0 {
		f = t
		goto d
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	c0 = int32(uint32(t) >> (uint(cZ) % 32))
	aI = cY + c0<<2
	c1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if c1 == 0 {
		f = t
		goto d
	}
	c2 = 32 - cZ
	if t == c1&-2 {
		goto bx
	}
	dl = c2
by:
	dm = 0
	aP = 1
	dn = c0
	aQ = aI
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dm != 0 {
		aR = 1
		goto B
	}
	do = 1
	dp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dp == do {
		aR = do
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dp | 1
	aR = 0
B:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	dr = (aP + dn) & int32(int64(int32(-1)<<(uint(dl)%32))^int64(int32(-1)))
	aS = dq + dr<<2
	ds = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ds == 0 {
		f = t
		goto d
	}
	if t == ds&-2 {
		goto bA
	}
bB:
	dm = aR
	aP = aP + 1
	dn = dr
	aQ = aS
	goto bz
bp:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+28))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G))), uint32(ht))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = hp * -1640531527
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = -2
	goto bq
br:
	hu = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cT = hu
	goto bs
d:
	if uint32(f) < 2 {
		goto m
	}
	fk = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if dM == 0 {
		fl = fk
		goto A
	}
	dN = base.I32_wrap_i64(fk) & 255
	dO = int32(uint32(f) >> (uint(dN) % 32))
	dP = 2
	W = dM + dO<<(uint(dP)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	dQ = 32 - dN
	aZ = W + int32(1)<<(uint(dQ)%32)<<(uint(dP)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aZ
	dR = *(*int32)(unsafe.Add(a, uint32(W)))
	if dR == 0 {
		goto bC
	}
	if f == dR&-2 {
		goto bD
	}
	d9 = dQ
bE:
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ea)
	eb = -1
	a6 = W
	a7 = 1
	ec = ea
	ed = dO
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = c + 32
	if ec != 0 {
		a8 = ee
		a9 = 1
		goto C
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ef == 1 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ef | 1
	a8 = c + 40
	a9 = 0
C:
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	eh = (a7 + ed) & int32(int64(eb<<(uint(d9)%32))^int64(eb))
	X = eg + eh<<2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	if eg != 0 {
		goto bH
	}
	ei = 0
bI:
	ba = X + ei<<2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ba
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if ej != 0 {
		goto bJ
	}
	eB = a8
bK:
	ka = *(*int64)(unsafe.Add(a, uint32(eB)))
	ae = ka
	goto n
bt:
	cW = 28
	goto bu
bv:
	t = -2
	goto bw
bx:
	c3 = aI + int32(1)<<(uint(c2)%32)<<2
	j = *(*int32)(unsafe.Add(a, uint32(c3)))
	if j == 0 {
		goto h
	}
	L = j & -1048576
	hy = *(*int32)(unsafe.Add(a, uint32(L)))
	if hy == 0 {
		goto bL
	}
	hz = *(*int32)(unsafe.Add(a, uint32(j-8)))
	c4 = hz & -4
bM:
	hA = *(*int32)(unsafe.Add(a, uint32(c4)))
	hB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hA)+8))))
	if hB != 0 {
		goto bN
	}
	c5 = L - -64
	hH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c5+int32(uint32(j)>>6)&16380-256)))))
	c6 = int32(uint32(j) >> 3)
	if int32(uint32(hH)>>(uint(c6)%32))&1 != 0 {
		goto h
	}
	c7 = 1
	c8 = c6&131071 + c7
	hI = 0
	hJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c5+int32(uint32(c8)>>3)&32764-256)))))
	if int32(uint32(hJ)>>(uint(c8)%32))&c7 == hI {
		goto h
	}
	c9 = 7
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	da = *(*int32)(unsafe.Add(a, uint32(hK<<2)+uint32(_consts[18])))
	if uint32(c9) <= uint32(da) {
		goto bO
	}
	db = da
bP:
	aJ = j | db
	aK = 0
	hL = m.G0
	u = hL - 16
	m.G0 = u
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(aK)
	hM = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hM+172)))
	if dc != 0 {
		goto bQ
	}
	df = aK
bR:
	aM = aJ & -1048576
	hN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if hN == 0 {
		goto bS
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aJ&-8-8)))
	dg = hO & -4
bT:
	hP = *(*int32)(unsafe.Add(a, uint32(dg)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+12))
	if hQ != 1 {
		goto bU
	}
	di = df
bV:
	if di == 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aN == 0 {
		goto D
	}
	hV = 8
	hW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)+8))))
	hX = hW - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aN)+8)), uint32(hX))
D:
	m.G0 = u + 16
h:
	hY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c3)))
	hZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	h0 = *(*int32)(unsafe.Add(a, uint32(aO&-1048576)+32))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+16)))
	if h1 == 1 {
		goto bW
	}
	dk = hZ
bX:
	h2 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if hY == h2 {
		f = t
		goto d
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	dl = 32 - h3
	goto by
bL:
	c4 = L + 32
	goto bM
bN:
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(hC)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto h
	}
	hD = *(*int32)(unsafe.Add(a, uint32(L)+32))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, hE, j, hG)
	a = m.M
	b = m.StepsLeft
	goto h
bO:
	db = c9
	goto bP
bQ:
	aL = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aL
	if aL != 0 {
		goto bY
	}
bZ:
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(de)
	df = de
	goto bR
bY:
	dd = 0
	m.StepsLeft = b - 1
	Fn1154(m, aL, 8495374, dd, u+8, 31, dd)
	a = m.M
	b = m.StepsLeft
	goto bZ
b0:
	dj = 0
	m.StepsLeft = b - 1
	Fn10874(m, dj, dj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	dg = aM + 32
	goto bT
bU:
	dh = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(dh)+3444))
	if hR == 0 {
		goto b0
	}
	hS = *(*int32)(unsafe.Add(a, uint32(dh)+3440))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.StepsLeft = b - 1
	Fn3524(m, hT, aJ)
	a = m.M
	b = m.StepsLeft
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	di = hU
	goto bV
bW:
	dk = aO
	goto bX
bA:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	if dq != 0 {
		goto b1
	}
	dt = 0
b2:
	du = aS + dt<<2
	k = *(*int32)(unsafe.Add(a, uint32(du)))
	if k == 0 {
		goto i
	}
	N = k & -1048576
	h5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if h5 == 0 {
		goto b3
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(k-8)))
	dv = h6 & -4
b4:
	h7 = *(*int32)(unsafe.Add(a, uint32(dv)))
	h8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h7)+8))))
	if h8 != 0 {
		goto b5
	}
	dw = N - -64
	ie = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dw+int32(uint32(k)>>6)&16380-256)))))
	dx = int32(uint32(k) >> 3)
	if int32(uint32(ie)>>(uint(dx)%32))&1 != 0 {
		goto i
	}
	dy = 1
	dz = dx&131071 + dy
	ig = 0
	ih = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dw+int32(uint32(dz)>>3)&32764-256)))))
	if int32(uint32(ih)>>(uint(dz)%32))&dy == ig {
		goto i
	}
	dA = 7
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	dB = *(*int32)(unsafe.Add(a, uint32(ii<<2)+uint32(_consts[18])))
	if uint32(dA) <= uint32(dB) {
		goto b6
	}
	dC = dB
b7:
	aT = k | dC
	aU = 0
	ij = m.G0
	v = ij - 16
	m.G0 = v
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(aU)
	ik = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(ik+172)))
	if dD != 0 {
		goto b8
	}
	dG = aU
b9:
	aW = aT & -1048576
	il = *(*int32)(unsafe.Add(a, uint32(aW)))
	if il == 0 {
		goto ca
	}
	im = *(*int32)(unsafe.Add(a, uint32(aT&-8-8)))
	dH = im & -4
cb:
	in = *(*int32)(unsafe.Add(a, uint32(dH)))
	io = *(*int32)(unsafe.Add(a, uint32(in)+12))
	if io != 1 {
		goto cc
	}
	dJ = dG
cd:
	if dJ == 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aX == 0 {
		goto E
	}
	it = 8
	iu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)+8))))
	iv = iu - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aX)+8)), uint32(iv))
E:
	m.G0 = v + 16
i:
	iw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(du)))
	ix = *(*int32)(unsafe.Add(a, uint32(aY)))
	iy = *(*int32)(unsafe.Add(a, uint32(aY&-1048576)+32))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+16)))
	if iz == 1 {
		goto ce
	}
	dL = ix
cf:
	iA = *(*int32)(unsafe.Add(a, uint32(dL)))
	if iw == iA {
		f = t
		goto d
	}
	goto bB
b1:
	dt = int32(1) << (uint(32-h4) % 32)
	goto b2
b3:
	dv = N + 32
	goto b4
b5:
	h9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(h9)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto i
	}
	ia = *(*int32)(unsafe.Add(a, uint32(N)+32))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	id = *(*int32)(unsafe.Add(a, uint32(ic<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, ib, k, id)
	a = m.M
	b = m.StepsLeft
	goto i
b6:
	dC = dA
	goto b7
b8:
	aV = *(*int32)(unsafe.Add(a, uint32(dD)+76))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aV
	if aV != 0 {
		goto cg
	}
ch:
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(dF)
	dG = dF
	goto b9
cg:
	dE = 0
	m.StepsLeft = b - 1
	Fn1154(m, aV, 8495374, dE, v+8, 31, dE)
	a = m.M
	b = m.StepsLeft
	goto ch
ci:
	dK = 0
	m.StepsLeft = b - 1
	Fn10874(m, dK, dK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	dH = aW + 32
	goto cb
cc:
	dI = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(dI)+3444))
	if ip == 0 {
		goto ci
	}
	iq = *(*int32)(unsafe.Add(a, uint32(dI)+3440))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	m.StepsLeft = b - 1
	Fn3524(m, ir, aT)
	a = m.M
	b = m.StepsLeft
	is = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	dJ = is
	goto cd
ce:
	dL = aY
	goto cf
bC:
	j8 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ae = j8
	goto n
cj:
	kb = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ae = kb
	goto n
bD:
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l == 0 {
		goto j
	}
	O = l & -1048576
	iB = *(*int32)(unsafe.Add(a, uint32(O)))
	if iB == 0 {
		goto ck
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l-8)))
	dS = iC & -4
cl:
	iD = *(*int32)(unsafe.Add(a, uint32(dS)))
	iE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iD)+8))))
	if iE != 0 {
		goto cm
	}
	dT = O - -64
	iK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dT+int32(uint32(l)>>6)&16380-256)))))
	dU = int32(uint32(l) >> 3)
	if int32(uint32(iK)>>(uint(dU)%32))&1 != 0 {
		goto j
	}
	dV = 1
	dW = dU&131071 + dV
	iL = 0
	iM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dT+int32(uint32(dW)>>3)&32764-256)))))
	if int32(uint32(iM)>>(uint(dW)%32))&dV == iL {
		goto j
	}
	dX = 7
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	dY = *(*int32)(unsafe.Add(a, uint32(iN<<2)+uint32(_consts[18])))
	if uint32(dX) <= uint32(dY) {
		goto cn
	}
	dZ = dY
co:
	a0 = l | dZ
	a1 = 0
	iO = m.G0
	w = iO - 16
	m.G0 = w
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(a1)
	iP = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iP+172)))
	if d0 != 0 {
		goto cp
	}
	d3 = a1
cq:
	a3 = a0 & -1048576
	iQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if iQ == 0 {
		goto cr
	}
	iR = *(*int32)(unsafe.Add(a, uint32(a0&-8-8)))
	d4 = iR & -4
cs:
	iS = *(*int32)(unsafe.Add(a, uint32(d4)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+12))
	if iT != 1 {
		goto ct
	}
	d6 = d3
cu:
	if d6 == 0 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if a4 == 0 {
		goto F
	}
	iY = 8
	iZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)+8))))
	i0 = iZ - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a4)+8)), uint32(i0))
F:
	m.G0 = w + 16
j:
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	i2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	i3 = *(*int32)(unsafe.Add(a, uint32(a5&-1048576)+32))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+16)))
	if i4 == 1 {
		goto cv
	}
	d8 = i2
cw:
	i5 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if i1 == i5 {
		goto cj
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	d9 = 32 - i6
	goto bE
ck:
	dS = O + 32
	goto cl
cm:
	iF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(iF)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto j
	}
	iG = *(*int32)(unsafe.Add(a, uint32(O)+32))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, iH, l, iJ)
	a = m.M
	b = m.StepsLeft
	goto j
cn:
	dZ = dX
	goto co
cp:
	a2 = *(*int32)(unsafe.Add(a, uint32(d0)+76))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = a2
	if a2 != 0 {
		goto cx
	}
cy:
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(d2)
	d3 = d2
	goto cq
cx:
	d1 = 0
	m.StepsLeft = b - 1
	Fn1154(m, a2, 8495374, d1, w+8, 31, d1)
	a = m.M
	b = m.StepsLeft
	goto cy
cz:
	d7 = 0
	m.StepsLeft = b - 1
	Fn10874(m, d7, d7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	d4 = a3 + 32
	goto cs
ct:
	d5 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(d5)+3444))
	if iU == 0 {
		goto cz
	}
	iV = *(*int32)(unsafe.Add(a, uint32(d5)+3440))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.StepsLeft = b - 1
	Fn3524(m, iW, a0)
	a = m.M
	b = m.StepsLeft
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	d6 = iX
	goto cu
cv:
	d8 = a5
	goto cw
bG:
	j9 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j9
	a8 = ee
	a9 = 1
	goto C
bH:
	ei = int32(1) << (uint(32-i7) % 32)
	goto bI
G:
	a6 = X
	a7 = a7 + 1
	ec = a9
	ed = eh
	goto bF
bJ:
	if ej&-2 != f {
		goto G
	}
	n = *(*int32)(unsafe.Add(a, uint32(ba)))
	if n == 0 {
		goto k
	}
	P = n & -1048576
	i8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if i8 == 0 {
		goto cA
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(n-8)))
	ek = i9 & -4
cB:
	ja = *(*int32)(unsafe.Add(a, uint32(ek)))
	jb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ja)+8))))
	if jb != 0 {
		goto cC
	}
	el = P - -64
	jh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(el+int32(uint32(n)>>6)&16380-256)))))
	em = int32(uint32(n) >> 3)
	if int32(uint32(jh)>>(uint(em)%32))&1 != 0 {
		goto k
	}
	en = 1
	eo = em&131071 + en
	ji = 0
	jj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(el+int32(uint32(eo)>>3)&32764-256)))))
	if int32(uint32(jj)>>(uint(eo)%32))&en == ji {
		goto k
	}
	ep = 7
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	eq = *(*int32)(unsafe.Add(a, uint32(jk<<2)+uint32(_consts[18])))
	if uint32(ep) <= uint32(eq) {
		goto cD
	}
	er = eq
cE:
	bb = n | er
	bc = 0
	jl = m.G0
	x = jl - 16
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(bc)
	jm = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jm+172)))
	if es != 0 {
		goto cF
	}
	ev = bc
cG:
	be = bb & -1048576
	jn = *(*int32)(unsafe.Add(a, uint32(be)))
	if jn == 0 {
		goto cH
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bb&-8-8)))
	ew = jo & -4
cI:
	jp = *(*int32)(unsafe.Add(a, uint32(ew)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+12))
	if jq != 1 {
		goto cJ
	}
	ey = ev
cK:
	if ey == 0 {
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bf == 0 {
		goto H
	}
	jv = 8
	jw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)+8))))
	jx = jw - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bf)+8)), uint32(jx))
H:
	m.G0 = x + 16
k:
	jy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(ba)))
	jz = *(*int32)(unsafe.Add(a, uint32(bg)))
	jA = *(*int32)(unsafe.Add(a, uint32(bg&-1048576)+32))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+16)))
	if jB == 1 {
		goto cL
	}
	eA = jz
cM:
	jC = *(*int32)(unsafe.Add(a, uint32(eA)))
	if jy != jC {
		goto G
	}
	eB = c + 40
	goto bK
cA:
	ek = P + 32
	goto cB
cC:
	jc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(jc)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto k
	}
	jd = *(*int32)(unsafe.Add(a, uint32(P)+32))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, je, n, jg)
	a = m.M
	b = m.StepsLeft
	goto k
cD:
	er = ep
	goto cE
cF:
	bd = *(*int32)(unsafe.Add(a, uint32(es)+76))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bd
	if bd != 0 {
		goto cN
	}
cO:
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(eu)
	ev = eu
	goto cG
cN:
	et = 0
	m.StepsLeft = b - 1
	Fn1154(m, bd, 8495374, et, x+8, 31, et)
	a = m.M
	b = m.StepsLeft
	goto cO
cP:
	ez = 0
	m.StepsLeft = b - 1
	Fn10874(m, ez, ez)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	ew = be + 32
	goto cI
cJ:
	ex = *(*int32)(unsafe.Add(a, uint32(be)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(ex)+3444))
	if jr == 0 {
		goto cP
	}
	js = *(*int32)(unsafe.Add(a, uint32(ex)+3440))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	m.StepsLeft = b - 1
	Fn3524(m, jt, bb)
	a = m.M
	b = m.StepsLeft
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	ey = ju
	goto cK
cL:
	eA = bg
	goto cM
bn:
	eJ = int32(1) << (uint(eE) % 32)
	goto bo
be:
	jI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	eS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = jI - eS
	A = Z
	B = ab
	C = f | eS
	goto b
bf:
	bl = eV
	goto bg
bj:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	eZ = 32 - eY
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	e1 = int32(uint32(f) >> (uint(eY) % 32))
	e2 = 2
	ac = e0 + e1<<(uint(e2)%32)
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(e3) < uint32(e2) {
		goto cQ
	}
	e5 = -1
	bm = 1
	e6 = ac
	e7 = e3
	e8 = e1
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7 | bn
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	bo = int32(int64(e5<<(uint(eZ)%32))^int64(e5)) & (bm + e8)
	bp = e9 + bo<<2
	fa = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(bn) < uint32(fa) {
		bm = bm + bn
		e6 = bp
		e7 = fa
		e8 = bo
		goto cR
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	fb = 2
	A = e9 + int32(1)<<(uint(32-jN)%32)<<(uint(fb)%32) + bo<<(uint(fb)%32)
	B = bp
	C = f
	goto b
bh:
	eX = eW << (uint(eU) % 32)
	goto bi
cQ:
	if e0 != 0 {
		goto cS
	}
	e4 = 0
cT:
	A = ac + e4<<2
	B = ac
	C = f
	goto b
cS:
	e4 = int32(1) << (uint(eZ) % 32)
	goto cT
bc:
	m.StepsLeft = b - 1
	Fn3403(m, l0, D)
	a = m.M
	b = m.StepsLeft
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = jQ
	goto c
}
func Fn3412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var P uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var iR, Q, iS, iT, W, dL, dM, dN, ac, a8, dO, dP, dQ, dR, dS, dT int32
	var iU, a9, dU, iV, iW, at, iX, dV, iY, dW, iZ, i0, i1, ba, i2, G int32
	var dX, i3, dY, bb, dZ, i4, d0, bc, d1, bd, i5, d2, i6, d3, d4, d5 int32
	var d6, d7, h, ad, d8, be, bf, bg, i7, i8, d9, i9, ae, ea, eb, ec int32
	var bh, ed, ee, au, bi, bj, ef, ja, eg, eh, bk, ei, ej, ek, bl, bm int32
	var el, jb, bn, em, en, af, ag, jc, jd, v, bo, av, eo, je, ep, eq int32
	var aw, jf, er, es, et, eu, bp, bq, br, bs, bt, jg, bu, ax, jh, bv int32
	var bw, ah, ji, jj, jk, jl, ev, ew, jm, c, jn, bx, X, e, by, f int32
	var bz, jo, ex, H, bA, ey, bB, ez, bC, eA, bD, eB, bE, eC, bF, eD int32
	var bG, eE, eF, jp, w, x, y, eG, I, jq, jr, js, o, eH, bH, ay int32
	var eI, jt, eJ, eK, az, ju, eL, eM, eN, eO, bI, bJ, bK, eP, bL, jv int32
	var bM, aA, jw, bN, bO, jx, jy, jz, jA, eQ, ai, jB, eR, J, bP, eS int32
	var bQ, eT, bR, eU, bS, eV, bT, eW, bU, eX, bV, eY, eZ, jC, z, A int32
	var B, aB, e0, bW, e1, jD, bX, e2, e3, jE, jF, jG, jH, e4, R, jI int32
	var e5, jJ, e6, jK, jL, aj, e7, bY, aC, e8, jM, jN, jO, e9, fa, fb int32
	var fc, fd, jP, fe, jQ, ff, C, S, bZ, k, ak, fg, fh, aD, jR, p int32
	var fi, jS, fj, b0, b1, jT, fk, fl, b2, fm, aE, fn, b3, jU, fo, b4 int32
	var b5, fp, fq, fr, fs, ft, j, jV, fu, fv, fw, fx, fy, fz, al, fA int32
	var fB, fC, fD, am, b6, jW, fE, fF, b7, fG, b8, b9, fH, jX, jY, jZ int32
	var fI, fJ, aF, fK, ca, j0, fL, fM, j1, fN, aG, aH, j2, fO, fP, cb int32
	var fQ, cc, fR, fS, cd, ce, j3, j4, cf, cg, j5, fT, ch, fU, fV, ci int32
	var j6, j7, j8, cj, j9, ck, Y, ka, fW, cl, fX, kb, fY, cm, cn, fZ int32
	var f0, kc, kd, ke, kf, q, f1, co, aI, f2, kg, f3, f4, aJ, kh, f5 int32
	var f6, f7, f8, cp, cq, cr, f9, cs, ki, ct, aK, kj, cu, cv, kk, kl int32
	var km, kn, ga, aL, ko, gb, K, cw, gc, cx, gd, cy, ge, cz, gf, cA int32
	var gg, cB, gh, cC, gi, gj, kp, D, E, F, gk, cD, cE, aM, gl, kq int32
	var gm, cF, cG, gn, gp, gq, gr, cH, cI, d, cJ, gs, gt, gu, gv, g int32
	var kr, gw, aN, gx, gy, ks, kt, gz, gA, aO, gB, gC, gD, an, gE, gF int32
	var ku, gG, kv, aP, gH, kw, kx, T, ky, ao, cK, kz, gI, gJ, cL, gK int32
	var cM, cN, gL, kA, kB, kC, gM, aQ, gN, gO, gP, gQ, gR, aR, gS, aS int32
	var gT, cO, kD, gU, kE, kF, gV, U, kG, ap, cP, kH, gW, gX, cQ, gY int32
	var cR, cS, gZ, kI, kJ, kK, g0, aT, g1, g2, g3, g4, g5, aU, g6, aV int32
	var g7, cT, kL, g8, kM, V, kN, aq, cU, kO, g9, ha, cV, hb, cW, cX int32
	var hc, kP, kQ, kR, hd, aW, he, hf, hg, hh, hi, aX, hj, aY, hk, cY int32
	var kS, hl, kT, hm, aZ, hn, Z, cZ, a0, kU, ho, hp, c0, hq, c1, hr int32
	var hs, c2, c3, kV, kW, c4, c5, kX, ht, c6, hu, hv, c7, kY, kZ, k0 int32
	var c8, k1, c9, aa, k2, hw, da, hx, k3, hy, db, dc, hz, hA, k4, hB int32
	var dd, hC, k5, de, hD, hE, k6, k7, k8, k9, hF, la, n, lb, hG, lc int32
	var hH, ld, le, lf, lg, lh, df, hI, li, lj, lk, dg, ll, lm, dh, ln int32
	var lo, lp, lq, i, lr, s, hJ, ls, hK, di, lt, lu, dj, lv, lw, lx int32
	var hL, hM, ly, dk, lz, lA, lB, hN, a1, lC, hO, dl, hP, dm, hQ, dn int32
	var hR, lD, hS, hT, hU, hV, t, lE, L, lF, lG, lH, lI, lJ, lK, lL int32
	var hW, lM, lN, lO, lP, lQ, do, lR, lS, hX, lT, hY, dp, lU, lV, dq int32
	var lW, lX, lY, hZ, h0, lZ, dr, l4, l5, l6, h1, a2, l7, h2, ds, h3 int32
	var dt, h4, du, h5, l8, h6, h7, h8, h9, u, l9, N, ma, mb, mc, md int32
	var me, mf, mg, ia, mh, mi, mj, mk, ml, dv, mm, mn, ib, ic, id, dw int32
	var ie, mo, ig, dx, dy, ih, mp, ii, ij, ik, il, r, mq, mr, ab, im int32
	var in, io, ar, dz, ip, iq, ir, is, it, iu, ms, dA, iv, mt, mu, a3 int32
	var mv, iw, mw, ix, mx, my, mz, dB, mA, O, iy, mB, iz, dC, iA, mC int32
	var iB, dD, iC, as, dE, mD, mE, iD, mF, iE, iF, mG, a4, mH, dF, dG int32
	var mI, dH, mJ, mK, mL, mM, l, iG, mN, iH, mO, mP, iI, mQ, mR, iJ int32
	var mS, mT, mU, mV, dI, mW, mX, iK, mY, iL, mZ, iM, iN, m0, m1, iO int32
	var m2, m3, iP, m4, m5, m6, m7, dJ, m8, m9, iQ, na, a5, nb, a6, nc int32
	var dK, nd, a7, ne int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iV, iW, iZ, i0, i1, i5, i6, jh, jm, jw, jD, jF, jK, jL, kj, k5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k7, ll, ln, lo, lp, lq, lC, lM, lR, l7, mh, mm, mt, mu, mx, my
	_, _, _, _, _ = mz, mW, mY, m8, na
	iR = m.G0
	Q = iR - 16
	m.G0 = Q
	if l1 == 0 {
		goto an
	}
	i5 = base.B2i32(uint32(l2) < 4081)
	if uint32(l2) < 4081 {
		goto ao
	}
	d2 = 4095
ap:
	i6 = base.B2i32(1044480 < uint32(l2))
	if 1044480 < uint32(l2) {
		goto aq
	}
	d3 = d2
ar:
	d4 = 16
	if uint32(l2) <= uint32(d4) {
		goto as
	}
	d5 = l2
at:
	if uint32(l2) < 4081 {
		goto au
	}
	d6 = 2093056
av:
	if 1044480 < uint32(l2) {
		goto aw
	}
	d7 = d6
ax:
	h = (d3 + d5) & d7
	ad = l1 & 1048575
	if ad == 0 {
		goto ay
	}
	c = l1 & -1048576
	jn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c|int32(uint32(l1)>>17)&4)+192))))
	if int32(uint32(jn)>>(uint(int32(uint32(l1)>>14))%32))&1 == 0 {
		goto az
	}
	ib = l1 & -16384
	ic = int32(uint32(l1) >> 4)
	id = ic & 1023
	dw = int32(uint32(id) >> 5)
	ie = dw << 2
	mo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ib|ie)+256))))
	ig = mo & (int32(-1) << (uint(ic) % 32))
	if ig == 0 {
		goto aA
	}
	ij = dw
	ik = ig
aB:
	il = base.I32_ctz(ik) | ij<<5
aC:
	r = (il-id)<<4 + 16
b:
	if r == h {
		l = l1
		goto a
	}
	if 1044481 <= uint32(h) {
		goto aD
	}
	if uint32(h) <= 4080 {
		goto aE
	}
	ab = (h + 4095) & 2093056
	im = 28 - base.I32_clz(ab-1)
	m.StepsLeft = b - 1
	in = Fn3409(m, l0, ab, im, 16, l3)
	a = m.M
	b = m.StepsLeft
	if in == 0 {
		goto aF
	}
	ar = in
aG:
	dz = ar & -1048576
	ip = int32(uint32(ar)>>15) & 28
	iq = dz | ip
	ir = 1
	is = 12
	it = int32(uint32(ar) >> (uint(is) % 32))
	iu = ir << (uint(it) % 32)
	ms = *(*int32)(unsafe.Add(a, uint32(iq)+52))
	*(*int32)(unsafe.Add(a, uint32(iq)+52)) = int32(int64(iu) | int64(ms))
	dA = it&255 + int32(uint32(ab)>>(uint(is)%32)) - ir
	iv = int32(uint32(dA) >> 5)
	if uint32(dA) < 256 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn10874(m, iv, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	nd = m.G0
	a7 = nd - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(a7))) = dK
	m.StepsLeft = b - 1
	ne = Fn10873(m, 8584077, a7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = ne
	base.Wasm_trap_unreachable()
	for {
	}
k:
	nb = m.G0
	a6 = nb - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	m.StepsLeft = b - 1
	nc = Fn10873(m, 8584077, a6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = nc
	base.Wasm_trap_unreachable()
	for {
	}
D:
	mZ = m.G1
	iM = 40
	*(*int32)(unsafe.Add(a, uint32(mZ+iM))) = iL
	iN = 8530256
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0+iM)))
	m.StepsLeft = b - 1
	iO = Fn927(m, m1)
	a = m.M
	b = m.StepsLeft
	m2 = *(*int32)(unsafe.Add(a, _consts[28]))
	if m2 < 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	m3 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	iP = m3
aJ:
	m4 = *(*int32)(unsafe.Add(a, _consts[29]))
	m5 = *(*int32)(unsafe.Add(a, _consts[30]))
	m6 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if m6 == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	m7 = Fn1018(m, iN)
	a = m.M
	b = m.StepsLeft
	dJ = 25925896
	m.StepsLeft = b - 1
	m8 = Fn985(m, iN, m7, 1, dJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, dJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, dJ)
	a = m.M
	b = m.StepsLeft
aK:
	m.StepsLeft = b - 1
	m9 = Fn1018(m, iO)
	a = m.M
	b = m.StepsLeft
	iQ = 25925896
	m.StepsLeft = b - 1
	na = Fn985(m, iO, m9, 1, iQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, iQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = m5
	*(*int32)(unsafe.Add(a, _consts[29])) = m4
	if base.B2i32(iP == 0) == 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
E:
	iH = 8530192
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO+40)))
	m.StepsLeft = b - 1
	iI = Fn927(m, mP)
	a = m.M
	b = m.StepsLeft
	mQ = *(*int32)(unsafe.Add(a, _consts[28]))
	if mQ < 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	mR = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	iJ = mR
aO:
	mS = *(*int32)(unsafe.Add(a, _consts[29]))
	mT = *(*int32)(unsafe.Add(a, _consts[30]))
	mU = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if mU == 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	mV = Fn1018(m, iH)
	a = m.M
	b = m.StepsLeft
	dI = 25925896
	m.StepsLeft = b - 1
	mW = Fn985(m, iH, mV, 1, dI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, dI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, dI)
	a = m.M
	b = m.StepsLeft
aP:
	m.StepsLeft = b - 1
	mX = Fn1018(m, iI)
	a = m.M
	b = m.StepsLeft
	iK = 25925896
	m.StepsLeft = b - 1
	mY = Fn985(m, iI, mX, 1, iK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, iK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = mT
	*(*int32)(unsafe.Add(a, _consts[29])) = mS
	if base.B2i32(iJ == 0) == 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
F:
	mN = m.G1
	*(*int32)(unsafe.Add(a, uint32(mN+40))) = iG
	goto E
G:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8609941
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8610234
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = Q + 16
	m.StepsLeft = b
	return l
an:
	if 1044481 <= uint32(l2) {
		goto aS
	}
	if uint32(l2) <= 4080 {
		goto aT
	}
	W = (l2 + 4095) & 2093056
	dL = 28 - base.I32_clz(W-1)
	m.StepsLeft = b - 1
	dM = Fn3409(m, l0, W, dL, 16, l3)
	a = m.M
	b = m.StepsLeft
	if dM == 0 {
		goto aU
	}
	ac = dM
aV:
	a8 = ac & -1048576
	dO = int32(uint32(ac)>>15) & 28
	dP = a8 | dO
	dQ = 1
	dR = 12
	dS = int32(uint32(ac) >> (uint(dR) % 32))
	dT = dQ << (uint(dS) % 32)
	iU = *(*int32)(unsafe.Add(a, uint32(dP)+52))
	*(*int32)(unsafe.Add(a, uint32(dP)+52)) = int32(int64(dT) | int64(iU))
	a9 = dS&255 + int32(uint32(W)>>(uint(dR)%32)) - dQ
	dU = int32(uint32(a9) >> 5)
	if uint32(a9) < 256 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn10874(m, dU, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = bd
	goto a
aS:
	m.StepsLeft = b - 1
	iS = Fn3407(m, l0, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	bd = iS
	goto n
aT:
	m.StepsLeft = b - 1
	iT = Fn3408(m, l0, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	bd = iT
	goto n
I:
	bd = d1
	goto n
aU:
	m.StepsLeft = b - 1
	dN = Fn3410(m, l0, W, dL, l3)
	a = m.M
	b = m.StepsLeft
	if dN == 0 {
		d1 = 0
		goto I
	}
	ac = dN
	goto aV
o:
	d1 = ac
	goto I
aW:
	iV = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a8+dU<<2)+84)), base.Ui32(int32(1)<<(uint(a9)%32))))
	if l3 != 0 {
		goto aX
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	iZ = 48
	i0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dW)+48))))
	i1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dW)+48)), base.Ui32(W)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(ba)+136))
	if i2 != 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+48))))
	i3 = *(*int32)(unsafe.Add(a, uint32(G)+60))
	dY = *(*int32)(unsafe.Add(a, uint32(G)+68))
	if dY == -1 {
		goto aY
	}
	bb = dY
aZ:
	if uint32(bb) <= uint32(dX) {
		goto a0
	}
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+72))))
	i4 = *(*int32)(unsafe.Add(a, uint32(G)+84))
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+92))
	if d0 == -1 {
		goto a1
	}
	bc = d0
a2:
	if uint32(dZ) < uint32(bc) {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3485(m, ba, G, 29, dZ, bc)
	a = m.M
	b = m.StepsLeft
p:
	goto o
aX:
	iW = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a8+dO)+116)), base.Ui32(dT)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[33])))
	dV = iX + W
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[33]))) = dV
	iY = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[34])))
	if uint32(dV) <= uint32(iY<<3) {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3683(m, at+4992)
	a = m.M
	b = m.StepsLeft
	goto o
aY:
	bb = i3
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3485(m, ba, G, 5, dX, bb)
	a = m.M
	b = m.StepsLeft
	goto o
a1:
	bc = i4
	goto a2
ao:
	d2 = 15
	goto ap
aq:
	d3 = 1048575
	goto ar
as:
	d5 = d4
	goto at
au:
	d6 = 8176
	goto av
aw:
	d7 = -1048576
	goto ax
J:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dG
	mI = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dH = dG + mI
	if dH == 0 {
		goto H
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[35]))
	mK = base.I32_rem_u_s(dH, mJ)
	if mK != 0 {
		goto H
	}
	if dF == 0 {
		goto G
	}
	mL = *(*int32)(unsafe.Add(a, _consts[36]))
	mM = base.I32_rem_u_s(dF, mL)
	if mM != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, dH)
	a = m.M
	b = m.StepsLeft
	l = l1
	goto a
a3:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8609515
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	mG = m.G0
	a4 = mG - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(a4))) = fl
	m.StepsLeft = b - 1
	mH = Fn10873(m, 8584077, a4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = mH
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[33])))
	iE = (h + 1048575) & -1048576
	iF = ah - iE
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[33]))) = mF - iF
	dF = iF
	dG = iE
	goto J
a9:
	mE = m.G1
	*(*int32)(unsafe.Add(a, uint32(mE+40))) = bw
	goto E
ay:
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+12)) = uint8(d8)
	*(*uint8)(unsafe.Add(a, uint32(Q)+8)) = uint8(d8)
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bf = be + 6328
	bg = Q + 8
	i7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)+48))))
	if i7 != 0 {
		goto ba
	}
bb:
	ae = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[37])))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[38]))))
	eb = 32 - ea
	if ae != 0 {
		goto bc
	}
	ec = 0
bd:
	bh = ae + ec<<2
	ed = -2
	ee = l1 * -480352335
	if uint32(ee) <= 1 {
		goto be
	}
	au = ee & ed
bf:
	bi = int32(uint32(au) >> (uint(ea) % 32))
	bj = bh + bi<<3
	ef = *(*int32)(unsafe.Add(a, uint32(ae+bi<<2)))
	if ef == 0 {
		af = bj
		goto l
	}
	if au == ef&-2 {
		goto bg
	}
bh:
	eg = -1
	eh = int32(int64(eg<<(uint(eb)%32)) ^ int64(eg))
	bk = eh & (bi + 1)
	ei = bh + bk<<3
	ej = *(*int32)(unsafe.Add(a, uint32(ae+bk<<2)))
	if ej == 0 {
		af = ei
		goto l
	}
	ek = bk
	bl = 2
	bm = ei
	el = ej
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == el&-2 {
		goto bj
	}
bk:
	bn = (ek + bl) & eh
	em = bh + bn<<3
	en = *(*int32)(unsafe.Add(a, uint32(ae+bn<<2)))
	if en != 0 {
		ek = bn
		bl = bl + 1
		bm = em
		el = en
		goto bi
	}
	af = em
l:
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+12)))
	if jd != 0 {
		goto bl
	}
bm:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if base.B2i32(uint32(h) < 1044481)|base.B2i32(uint32(ah) <= uint32(h)) != 0 {
		r = ah
		goto b
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+20)))
	if ji != 0 {
		goto a8
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	if jj == 2 {
		goto bn
	}
bo:
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ev = (h + 1048575) & -1048576
	ew = ah - ev
	jm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(jl)+48)), base.Ui32(ew)))
	dF = ew
	dG = ev
	goto J
bp:
	jc = m.G1
	*(*int32)(unsafe.Add(a, uint32(jc+40))) = d9
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	if i8 != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf
	m.StepsLeft = b - 1
	d9 = Fn1044(m, bf)
	a = m.M
	b = m.StepsLeft
	if d9 != 0 {
		goto bp
	}
	i9 = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+4)) = uint8(i9)
	goto bb
bc:
	ec = int32(1) << (uint(eb) % 32)
	goto bd
be:
	au = ed
	goto bf
bg:
	ja = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ja == l1 {
		af = bj
		goto l
	}
	goto bh
bj:
	jb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if jb == l1 {
		af = bm
		goto l
	}
	goto bk
bl:
	v = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bo = 0
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	eo = av & 128
	je = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ep = av & 15
	if ep == bo {
		bq = bo
		br = bo
		goto q
	}
	eq = m.G1
	aw = eq + 52
	jf = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	er = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if jf != er&1073741823 {
		bv = 63
		goto r
	}
	if av&3 != 1 {
		goto K
	}
	es = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if es == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = es - 1
	bw = 0
br:
	if bw != 0 {
		goto a9
	}
	goto bm
r:
	bw = bv
	goto br
q:
	bs = v + 4
bs:
	P++
	if P&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	jg = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bs))), base.Ui32(bt), base.Ui32(bq)))
	if bt != jg {
		goto bs
	}
	bu = 0
	if base.B2i32(ep == bu)|base.B2i32(eo == bu) == bu {
		goto bt
	}
bu:
	ax = 0
	if base.B2i32(je == ax)&base.B2i32(ax <= bt) != 0 {
		bv = ax
		goto r
	}
	jh = base.AtomicNotify(m, bs, int32(0), int32(1))
	bv = ax
	goto r
K:
	if eo != 0 {
		goto bv
	}
bw:
	et = er << 1 & (av << 29) >> 31 & 2147483647
	eu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bp
	if bp == eq+124 {
		bq = et
		br = aw
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bp-4))) = eu
	bq = et
	br = aw
	goto q
bv:
	*(*int32)(unsafe.Add(a, uint32(aw)+80)) = v + 16
	goto bw
bt:
	*(*int32)(unsafe.Add(a, uint32(br)+80)) = 0
	goto bu
bn:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+21)))
	if jk == 0 {
		r = ah
		goto b
	}
	goto bo
az:
	bx = int32(uint32(l1) >> 12)
	X = bx & 255
	e = int32(uint32(X) >> 5)
	by = int32(-1) << (uint(bx) % 32)
	f = c + 84
	bz = f + e<<2
	jo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)))))
	ex = by & jo
	if ex != 0 {
		w = ex
		x = e
		goto c
	}
	H = 256
	bA = e + 1
	if bA == 8 {
		y = H
		goto d
	}
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bA<<2)))))
	if ey != 0 {
		w = ey
		x = bA
		goto c
	}
	bB = e + 2
	if bB == 8 {
		y = H
		goto d
	}
	ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bB<<2)))))
	if ez != 0 {
		w = ez
		x = bB
		goto c
	}
	bC = e + 3
	if bC == 8 {
		y = H
		goto d
	}
	eA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bC<<2)))))
	if eA != 0 {
		w = eA
		x = bC
		goto c
	}
	bD = e + 4
	if bD == 8 {
		y = H
		goto d
	}
	eB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bD<<2)))))
	if eB != 0 {
		w = eB
		x = bD
		goto c
	}
	bE = e + 5
	if bE == 8 {
		y = H
		goto d
	}
	eC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bE<<2)))))
	if eC != 0 {
		w = eC
		x = bE
		goto c
	}
	bF = e + 6
	if bF == 8 {
		y = H
		goto d
	}
	eD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bF<<2)))))
	if eD != 0 {
		w = eD
		x = bF
		goto c
	}
	bG = e + 7
	if bG == 8 {
		y = H
		goto d
	}
	eE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bG<<2)))))
	if eE != 0 {
		w = eE
		x = bG
		goto c
	}
	if e == 0 {
		y = H
		goto d
	}
	eF = e | 8
	jp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+eF<<2)))))
	w = jp
	x = eF
c:
	y = base.I32_ctz(w) | x<<5
d:
	eG = bx & 31
	I = (y-X)<<12 + 4096
	if base.B2i32(uint32(h) < 4081)|base.B2i32(uint32(I) <= uint32(h)) != 0 {
		goto j
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+292)))
	if jq != 2 {
		goto s
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if jr != 1 {
		goto s
	}
	js = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+288))))
	if js == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	eH = Fn1044(m, o+6328)
	a = m.M
	b = m.StepsLeft
	if eH != 0 {
		iL = eH
		goto D
	}
	m.StepsLeft = b - 1
	Fn3413(m, l0)
	a = m.M
	b = m.StepsLeft
	bH = 0
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	eI = ay & 128
	jt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	eJ = ay & 15
	if eJ == bH {
		bJ = bH
		bK = bH
		goto t
	}
	eK = m.G1
	az = eK + 52
	ju = *(*int32)(unsafe.Add(a, uint32(az)+20))
	eL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	if ju != eL&1073741823 {
		bN = 63
		goto u
	}
	if ay&3 != 1 {
		goto L
	}
	eM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	if eM == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42]))) = eM - 1
	bO = 0
bx:
	if bO != 0 {
		iG = bO
		goto F
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+292)))
	if jx != 2 {
		goto s
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if jy != 0 {
		goto j
	}
s:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	if jz == 2 {
		goto by
	}
bz:
	eQ = 4096
	if uint32(h) <= uint32(eQ) {
		goto bA
	}
	ai = h
bB:
	jB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)))))
	eR = jB & by
	if eR != 0 {
		z = eR
		A = e
		goto e
	}
	J = 256
	bP = e + 1
	if bP == 8 {
		B = J
		goto f
	}
	eS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bP<<2)))))
	if eS != 0 {
		z = eS
		A = bP
		goto e
	}
	bQ = e + 2
	if bQ == 8 {
		B = J
		goto f
	}
	eT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bQ<<2)))))
	if eT != 0 {
		z = eT
		A = bQ
		goto e
	}
	bR = e + 3
	if bR == 8 {
		B = J
		goto f
	}
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bR<<2)))))
	if eU != 0 {
		z = eU
		A = bR
		goto e
	}
	bS = e + 4
	if bS == 8 {
		B = J
		goto f
	}
	eV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bS<<2)))))
	if eV != 0 {
		z = eV
		A = bS
		goto e
	}
	bT = e + 5
	if bT == 8 {
		B = J
		goto f
	}
	eW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bT<<2)))))
	if eW != 0 {
		z = eW
		A = bT
		goto e
	}
	bU = e + 6
	if bU == 8 {
		B = J
		goto f
	}
	eX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bU<<2)))))
	if eX != 0 {
		z = eX
		A = bU
		goto e
	}
	bV = e + 7
	if bV == 8 {
		B = J
		goto f
	}
	eY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+bV<<2)))))
	if eY != 0 {
		z = eY
		A = bV
		goto e
	}
	if e == 0 {
		B = J
		goto f
	}
	eZ = e | 8
	jC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+eZ<<2)))))
	z = jC
	A = eZ
e:
	B = base.I32_ctz(z) | A<<5
f:
	aB = (B-X)<<12 + 4096
	if aB == ai {
		goto j
	}
	e0 = X - 1
	bW = e0 + int32(uint32(aB)>>12)
	e1 = int32(uint32(bW) >> 5)
	if 256 <= uint32(bW) {
		a5 = e1
		goto k
	}
	jD = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(f+e1<<2))), base.Ui32(base.I32_rotl(int32(-2), bW))))
	bX = int32(uint32(ai)>>12) + e0
	e2 = int32(uint32(bX) >> 5)
	if 256 <= uint32(bX) {
		a5 = e2
		goto k
	}
	e3 = 1
	jE = 0
	jF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(f+e2<<2))), base.Ui32(e3<<(uint(bX)%32))))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	if jG == e3 {
		goto bC
	}
	e4 = jE
bD:
	R = aB - ai
	jI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>15)&28)+116))))
	if int32(uint32(jI)>>(uint(eG)%32))&1 != 0 {
		goto bE
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e4 != 0 {
		goto bF
	}
bG:
	jL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e6)+48)), base.Ui32(R)))
bH:
	aj = l1 + ai
	e7 = 256
	if uint32(e7) <= uint32(R) {
		goto bI
	}
	bY = R
bJ:
	if bY != 0 {
		goto bK
	}
bL:
	aC = aB + ad
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if jM == 1 {
		goto bM
	}
	if e8 != 1 {
		goto M
	}
	jP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+152))))
	if jP != 0 {
		goto M
	}
	fe = 0
	C = fe
	S = -1
	bZ = 1
	k = fe
N:
	if aC != 1048576 {
		goto bN
	}
bO:
	if 32 <= uint32(R) {
		goto bP
	}
	p = 0
bQ:
	if k == 0 {
		goto O
	}
	fi = 16
	jS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fj = p - jS + fi
	if uint32(fj) <= 1044479 {
		goto bR
	}
	b2 = fi
bS:
	fm = k + b2<<2
	aE = *(*int32)(unsafe.Add(a, uint32(fm)))
	if aE == 0 {
		goto bT
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(b3&-2))) = b3&1 | p
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = p
bU:
	*(*int32)(unsafe.Add(a, uint32(fm))) = p
	jU = *(*int32)(unsafe.Add(a, uint32(k)+68))
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = int32(int64(jU) | int64(int32(1)<<(uint(b2)%32)))
O:
	if bZ != 0 {
		l = l1
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	fN = j1 & 131071
	if fN != 0 {
		goto bV
	}
	aG = 17
bW:
	if aG == S {
		l = l1
		goto a
	}
	if uint32(S) < 18 {
		goto bX
	}
	m.StepsLeft = b - 1
	Fn10874(m, -1, 18)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if base.B2i32(1044480 < uint32(h))|base.B2i32(uint32(h) <= uint32(I)) != 0 {
		r = I
		goto b
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+292)))
	if kd != 2 {
		goto v
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if ke != 1 {
		goto v
	}
	kf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+288))))
	if kf == 0 {
		r = I
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f1 = Fn1044(m, q+6328)
	a = m.M
	b = m.StepsLeft
	if f1 != 0 {
		iL = f1
		goto D
	}
	m.StepsLeft = b - 1
	Fn3413(m, l0)
	a = m.M
	b = m.StepsLeft
	co = 0
	aI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	f2 = aI & 128
	kg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	f3 = aI & 15
	if f3 == co {
		cq = co
		cr = co
		goto w
	}
	f4 = m.G1
	aJ = f4 + 52
	kh = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[41])))
	if kh != f5&1073741823 {
		cu = 63
		goto x
	}
	if aI&3 != 1 {
		goto P
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42])))
	if f6 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42]))) = f6 - 1
	cv = 0
bY:
	if cv != 0 {
		iG = cv
		goto F
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+292)))
	if kk != 2 {
		goto v
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if kl != 0 {
		r = I
		goto b
	}
v:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	if km == 2 {
		goto bZ
	}
b0:
	ga = 4096
	if uint32(h) <= uint32(ga) {
		goto b1
	}
	aL = h
b2:
	ko = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)))))
	gb = ko & by
	if gb != 0 {
		goto b3
	}
	K = 256
	cw = e + 1
	if cw == 8 {
		F = K
		goto g
	}
	gc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+cw<<2)))))
	if gc != 0 {
		D = cw
		E = gc
		goto h
	}
	cx = e + 2
	if cx == 8 {
		F = K
		goto g
	}
	gd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+cx<<2)))))
	if gd != 0 {
		D = cx
		E = gd
		goto h
	}
	cy = e + 3
	if cy == 8 {
		F = K
		goto g
	}
	ge = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+cy<<2)))))
	if ge != 0 {
		D = cy
		E = ge
		goto h
	}
	cz = e + 4
	if cz == 8 {
		F = K
		goto g
	}
	gf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+cz<<2)))))
	if gf != 0 {
		D = cz
		E = gf
		goto h
	}
	cA = e + 5
	if cA == 8 {
		F = K
		goto g
	}
	gg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+cA<<2)))))
	if gg != 0 {
		D = cA
		E = gg
		goto h
	}
	cB = e + 6
	if cB == 8 {
		F = K
		goto g
	}
	gh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+cB<<2)))))
	if gh != 0 {
		D = cB
		E = gh
		goto h
	}
	cC = e + 7
	if cC == 8 {
		F = K
		goto g
	}
	gi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+cC<<2)))))
	if gi != 0 {
		D = cC
		E = gi
		goto h
	}
	if e == 0 {
		F = K
		goto g
	}
	gj = e | 8
	kp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+gj<<2)))))
	D = gj
	E = kp
h:
	F = base.I32_ctz(E) | D<<5
g:
	gk = aL + ad
	if 1048576 < uint32(gk) {
		r = I
		goto b
	}
	cD = (F-X)<<12 + 4096
	cE = cD + ad
	aM = int32(uint32(cE) >> 17)
	if 1048576 <= uint32(cE) {
		dK = aM
		goto m
	}
	gl = aM << 2
	kq = *(*int32)(unsafe.Add(a, uint32(gl+(c+52))))
	gm = kq & (int32(-1) << (uint(int32(uint32(cE)>>12)) % 32))
	if gm == 0 {
		goto b4
	}
	gq = aM
	gr = gm
b5:
	cH = base.I32_ctz(gr)<<12 | gq<<17
b6:
	if uint32(cH) < uint32(gk) {
		r = I
		goto b
	}
	cI = 16
	d = cH + c - cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gs = d - cJ + cI
	if uint32(gs) <= 1044479 {
		goto b7
	}
	g = cI
b8:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if kr == 1 {
		goto b9
	}
ca:
	aP = aL - cD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cJ + aP
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if kw == 1 {
		goto cb
	}
	if gH == 1 {
		goto cc
	}
cd:
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if kF != 0 {
		goto ce
	}
	gV = 96
cf:
	U = l0 + gV
	kG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = d - kG + 16
	if int32(uint32(ap)>>(uint(g-base.B2i32(7 < uint32(g))+5)%32)) != 0 {
		goto i
	}
	if 17 <= uint32(g) {
		goto cg
	}
	cP = U + g<<2
	kH = *(*int32)(unsafe.Add(a, uint32(cP)))
	if kH == d {
		goto ch
	}
ci:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gY = -2
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(cQ&gY))) = cR | cQ&cS
	*(*int32)(unsafe.Add(a, uint32(cR&gY)+4)) = cQ | cR&cS
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	gZ = cS << (uint(g) % 32)
	kI = *(*int32)(unsafe.Add(a, uint32(cP)))
	if kI != 0 {
		goto cj
	}
	kK = *(*int32)(unsafe.Add(a, uint32(U)+68))
	g0 = kK & int32(int64(gZ)^int64(int32(-1)))
ck:
	*(*int32)(unsafe.Add(a, uint32(U)+68)) = g0
	if uint32(ap) < 32 {
		goto i
	}
	if 8 <= uint32(g) {
		goto cl
	}
cm:
	aT = 26 - base.I32_clz(ap|1)
	if uint32(g) <= 7 {
		goto cn
	}
	g3 = 16
	if uint32(g3) <= uint32(aT) {
		goto co
	}
	g4 = aT
cp:
	g5 = g4 + 1
	if 2097152 <= uint32(ap) {
		goto cq
	}
	aU = g5
Q:
	g6 = U + aU<<2
	aV = *(*int32)(unsafe.Add(a, uint32(g6)))
	if aV == 0 {
		goto cr
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(cT&-2))) = cT&1 | d
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = d
cs:
	*(*int32)(unsafe.Add(a, uint32(g6))) = d
	kL = *(*int32)(unsafe.Add(a, uint32(U)+68))
	*(*int32)(unsafe.Add(a, uint32(U)+68)) = int32(int64(kL) | int64(int32(1)<<(uint(aU)%32)))
i:
	hB = X - 1
	dd = hB + int32(uint32(cD)>>12)
	hC = int32(uint32(dd) >> 5)
	if 256 <= uint32(dd) {
		a5 = hC
		goto k
	}
	k5 = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(f+hC<<2))), base.Ui32(base.I32_rotl(int32(-2), dd))))
	de = int32(uint32(aL)>>12) + hB
	hD = int32(uint32(de) >> 5)
	if 256 <= uint32(de) {
		a5 = hD
		goto k
	}
	hE = 1
	k6 = 0
	k7 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(f+hD<<2))), base.Ui32(hE<<(uint(de)%32))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	if k8 == hE {
		goto ct
	}
	hF = k6
cu:
	la = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>15)&28)+116))))
	if int32(uint32(la)>>(uint(eG)%32))&1 != 0 {
		goto cv
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ln = 48
	lo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dh)+48))))
	lp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dh)+48)), base.Ui32(aP)))
	if hF != 0 {
		goto cw
	}
cx:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(i)+136))
	if lr != 0 {
		l = l1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	ls = *(*int32)(unsafe.Add(a, uint32(s)+60))
	hK = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if hK == -1 {
		goto cy
	}
	di = hK
cz:
	if uint32(di) <= uint32(hJ) {
		goto cA
	}
	hX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+72))))
	lT = *(*int32)(unsafe.Add(a, uint32(s)+84))
	hY = *(*int32)(unsafe.Add(a, uint32(s)+92))
	if hY == -1 {
		goto cB
	}
	dp = hY
cC:
	if uint32(hX) < uint32(dp) {
		l = l1
		goto a
	}
	lU = 29
	lV = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(lV+172)))
	lW = *(*int32)(unsafe.Add(a, uint32(dq)+112))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+968))
	if lX != 0 {
		goto y
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	hZ = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+2349)) = uint16(hZ)
	h0 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2348)) = uint8(h0)
	*(*uint8)(unsafe.Add(a, uint32(i)+2351)) = uint8(hZ)
	*(*int64)(unsafe.Add(a, uint32(i)+2340)) = base.I64_extend_i32_u(hX) | base.I64_extend_i32_u(dp)<<32
	if lY == h0 {
		goto cD
	}
	mj = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2316)) = uint8(mj)
	mk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if mk != 99 {
		goto y
	}
cE:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+3196)), uint32(lU))
	ml = *(*int32)(unsafe.Add(a, uint32(i)))
	dv = *(*int32)(unsafe.Add(a, uint32(ml)+68))
	mm = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dv)+1260)), base.Ui32(int32(2))))
	mn = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dv)+1276)), uint32(mn))
	m.StepsLeft = b - 1
	Fn7353(m, dv)
	a = m.M
	b = m.StepsLeft
y:
	l = l1
	goto a
u:
	bO = bN
	goto bx
t:
	eP = o + 6332
cF:
	P++
	if P&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	jv = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(eP))), base.Ui32(bL), base.Ui32(bJ)))
	if bL != jv {
		goto cF
	}
	bM = 0
	if base.B2i32(eJ == bM)|base.B2i32(eI == bM) == bM {
		goto cG
	}
cH:
	aA = 0
	if base.B2i32(jt == aA)&base.B2i32(aA <= bL) != 0 {
		bN = aA
		goto u
	}
	jw = base.AtomicNotify(m, eP, int32(0), int32(1))
	bN = aA
	goto u
L:
	if eI != 0 {
		goto cI
	}
cJ:
	eN = eL << 1 & (ay << 29) >> 31 & 2147483647
	eO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bI
	if bI == eK+124 {
		bJ = eN
		bK = az
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bI-4))) = eO
	bJ = eN
	bK = az
	goto t
cI:
	*(*int32)(unsafe.Add(a, uint32(az)+80)) = o + 6344
	goto cJ
cG:
	*(*int32)(unsafe.Add(a, uint32(bK)+80)) = 0
	goto cH
by:
	jA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+152))))
	if jA == 0 {
		goto j
	}
	goto bz
bA:
	ai = eQ
	goto bB
bC:
	jH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+152))))
	e4 = base.B2i32(jH == 0)
	goto bD
bE:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[33]))) = jJ - R
	goto bH
bF:
	jK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e6)+56)), base.Ui32(R)))
	goto bG
bI:
	bY = e7
	goto bJ
bK:
	base.MemoryFill(m, aj, int32(75), bY)
	goto bL
bM:
	if e8 != 1 {
		goto R
	}
	jN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+152))))
	if jN != 0 {
		goto R
	}
	fb = -1
	fc = 1
	fd = 0
cK:
	C = fd
	S = fb
	bZ = fc
	k = c + 200
	goto N
R:
	jO = *(*int32)(unsafe.Add(a, uint32(c)+268))
	e9 = jO & 131071
	if e9 != 0 {
		goto cL
	}
	fa = 17
cM:
	fb = fa
	fc = 0
	fd = l0 + 184
	goto cK
cL:
	fa = base.I32_clz(e9) ^ 31
	goto cM
M:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if jQ != 0 {
		goto cN
	}
	ff = l0 + 96
cO:
	C = 0
	S = -1
	bZ = 1
	k = ff
	goto N
cN:
	ff = l0 + 24
	goto cO
cP:
	fo = fg & (int32(-1) << (uint(fh) % 32))
	if fo == 0 {
		goto cQ
	}
	fr = fo
	fs = ak
cR:
	ft = base.I32_ctz(fr)<<12 | fs<<17
cS:
	j = ft + c - 16
	jV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aj
	if k == 0 {
		goto S
	}
	fu = 16
	fv = j + fu
	fw = fv - jV
	if uint32(fw) <= 1044479 {
		goto cT
	}
	al = fu
cU:
	fA = fv - aj
	if uint32(fA) <= 1044479 {
		goto cV
	}
	am = 16
cW:
	if al == am {
		goto S
	}
	if 17 <= uint32(al) {
		goto cX
	}
	b6 = k + al<<2
	jW = *(*int32)(unsafe.Add(a, uint32(b6)))
	if jW == j {
		goto cY
	}
cZ:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fG = -2
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(b7&fG))) = b8 | b7&b9
	*(*int32)(unsafe.Add(a, uint32(b8&fG)+4)) = b7 | b8&b9
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	fH = b9 << (uint(al) % 32)
	jX = *(*int32)(unsafe.Add(a, uint32(b6)))
	if jX != 0 {
		goto c0
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(k)+68))
	fI = jZ & int32(int64(fH)^int64(int32(-1)))
c1:
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = fI
	if 17 <= uint32(am) {
		goto c2
	}
	fJ = k + am<<2
	aF = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if aF == 0 {
		goto c3
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(ca&-2))) = ca&1 | j
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = j
c4:
	*(*int32)(unsafe.Add(a, uint32(fJ))) = j
	j0 = *(*int32)(unsafe.Add(a, uint32(k)+68))
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = int32(int64(j0) | int64(int32(1)<<(uint(am)%32)))
S:
	goto O
bN:
	ak = int32(uint32(aC) >> 17)
	if 1048576 <= uint32(aC) {
		dK = ak
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c+ak<<2)+52))
	fh = int32(uint32(aC) >> 12)
	if int32(uint32(fg)>>(uint(fh)%32))&1 == 0 {
		goto cP
	}
	goto bO
bP:
	aD = R + aj - 16
	jR = 0
	*(*uint8)(unsafe.Add(a, uint32(aD)+12)) = uint8(jR)
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(aD))) = 0
	p = aD
	goto bQ
bR:
	b0 = 26 - base.I32_clz(fj|1)
	b1 = 16
	jT = base.B2i32(uint32(b0) < uint32(b1))
	if uint32(b0) < uint32(b1) {
		goto c5
	}
	fk = b1
c6:
	fl = fk + 1
	if jT == 0 {
		goto a7
	}
	b2 = fl
	goto bS
c5:
	fk = b0
	goto c6
bT:
	fn = p | 1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(p))) = fn
	goto bU
cQ:
	b4 = ak<<2 + c + 56
	b5 = ak
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 == 7 {
		ft = 1048576
		goto cS
	}
	fp = b5 + 1
	fq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if fq == 0 {
		b4 = b4 + 4
		b5 = fp
		goto c7
	}
	fr = fq
	fs = fp
	goto cR
c2:
	fM = 17
	m.StepsLeft = b - 1
	Fn10874(m, fM, fM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	fL = 17
	m.StepsLeft = b - 1
	Fn10874(m, fL, fL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	fx = 16
	fy = 26 - base.I32_clz(fw|1)
	if uint32(fx) <= uint32(fy) {
		goto c8
	}
	fz = fy
c9:
	al = fz + 1
	goto cU
c8:
	fz = fx
	goto c9
cV:
	fB = 16
	fC = 26 - base.I32_clz(fA|1)
	if uint32(fB) <= uint32(fC) {
		goto da
	}
	fD = fC
db:
	am = fD + 1
	goto cW
da:
	fD = fB
	goto db
cY:
	fE = *(*int32)(unsafe.Add(a, uint32(j)))
	if fE&1 != 0 {
		goto dc
	}
	fF = fE & -2
dd:
	*(*int32)(unsafe.Add(a, uint32(b6))) = fF
	goto cZ
dc:
	fF = 0
	goto dd
c0:
	jY = *(*int32)(unsafe.Add(a, uint32(k)+68))
	fI = int32(int64(jY) | int64(fH))
	goto c1
c3:
	fK = j | 1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = fK
	*(*int32)(unsafe.Add(a, uint32(j))) = fK
	goto c4
bV:
	aG = base.I32_clz(fN) ^ 31
	goto bW
T:
	ck = C + aG<<2
	Y = *(*int32)(unsafe.Add(a, uint32(ck)))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if ka != 0 {
		goto de
	}
	if Y == 0 {
		goto df
	}
	kb = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fY = -2
	cm = kb & fY
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(cn&fY)+16)) = cn&1 | c
dg:
	fZ = 76
dh:
	f0 = fZ + C
	kc = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = int32(int64(kc) | int64(int32(1)<<(uint(aG)%32)))
	l = l1
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if fV == 0 {
		goto di
	}
	ci = C + 76
	j6 = *(*int32)(unsafe.Add(a, uint32(fV)+16))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(j6&-2)+157)))
	if j7 != 0 {
		cj = ci
		goto V
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = j8 | ch
	goto T
W:
	j5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	fT = cf
	ch = cg
	fU = j5 & (cg ^ -1)
	goto U
bX:
	aH = C + S<<2
	j2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if j2 == c {
		goto dj
	}
dk:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fQ = -2
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fR = 1
	*(*int32)(unsafe.Add(a, uint32(cb&fQ)+12)) = cc | cb&fR
	*(*int32)(unsafe.Add(a, uint32(cc&fQ)+16)) = cb | cc&fR
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if fS == 0 {
		goto dl
	}
	cd = int32(1) << (uint(S) % 32)
	ce = C + 72
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+157)))
	if j3 == 0 {
		cf = ce
		cg = cd
		goto W
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	fT = ce
	ch = cd
	fU = int32(int64(j4) | int64(cd))
	goto U
dj:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fO&1 != 0 {
		goto dm
	}
	fP = fO & -2
dn:
	*(*int32)(unsafe.Add(a, uint32(aH))) = fP
	goto dk
dm:
	fP = 0
	goto dn
dl:
	cf = C + 72
	cg = int32(1) << (uint(S) % 32)
	goto W
V:
	j9 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = j9 & (ch ^ -1)
	goto T
di:
	cj = C + 76
	goto V
de:
	if Y == 0 {
		goto do
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(cl&-2)+12)) = cl&1 | c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = c
dp:
	*(*int32)(unsafe.Add(a, uint32(ck))) = c
	fZ = 72
	goto dh
do:
	fW = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fW
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fW
	goto dp
df:
	fX = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fX
	*(*int32)(unsafe.Add(a, uint32(ck))) = c
	goto dg
x:
	cv = cu
	goto bY
w:
	f9 = q + 6332
dq:
	P++
	if P&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[41])))
	ki = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f9))), base.Ui32(cs), base.Ui32(cq)))
	if cs != ki {
		goto dq
	}
	ct = 0
	if base.B2i32(f3 == ct)|base.B2i32(f2 == ct) == ct {
		goto dr
	}
ds:
	aK = 0
	if base.B2i32(kg == aK)&base.B2i32(aK <= cs) != 0 {
		cu = aK
		goto x
	}
	kj = base.AtomicNotify(m, f9, int32(0), int32(1))
	cu = aK
	goto x
P:
	if f2 != 0 {
		goto dt
	}
du:
	f7 = f5 << 1 & (aI << 29) >> 31 & 2147483647
	f8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43])))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(f8))) = cp
	if cp == f4+124 {
		cq = f7
		cr = aJ
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(cp-4))) = f8
	cq = f7
	cr = aJ
	goto w
dt:
	*(*int32)(unsafe.Add(a, uint32(aJ)+80)) = q + 6344
	goto du
dr:
	*(*int32)(unsafe.Add(a, uint32(cr)+80)) = 0
	goto ds
bZ:
	kn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+152))))
	if kn == 0 {
		r = I
		goto b
	}
	goto b0
b1:
	aL = ga
	goto b2
b3:
	D = e
	E = gb
	goto h
b4:
	cF = aM
	cG = c + gl + 56
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cF == 7 {
		cH = 1048576
		goto b6
	}
	gn = cF + 1
	gp = *(*int32)(unsafe.Add(a, uint32(cG)))
	if gp == 0 {
		cF = gn
		cG = cG + 4
		goto dv
	}
	gq = gn
	gr = gp
	goto b5
b7:
	gt = 16
	gu = 26 - base.I32_clz(gs|1)
	if uint32(gt) <= uint32(gu) {
		goto dw
	}
	gv = gu
dx:
	g = gv + 1
	goto b8
dw:
	gv = gt
	goto dx
b9:
	gw = cJ + 4095
	aN = gw & -4096
	if aN == 0 {
		goto a6
	}
	gx = d & -4096
	if gx == aN {
		goto a5
	}
	gy = *(*int32)(unsafe.Add(a, _consts[36]))
	ks = base.I32_rem_u_s(aN, gy)
	if ks != 0 {
		goto a4
	}
	kt = base.I32_rem_u_s(gx-aN, gy)
	if kt != 0 {
		goto a3
	}
	gz = d & -1048576
	gA = 12
	aO = int32(uint32(gw-gz) >> (uint(gA) % 32))
	gB = int32(uint32(d)>>(uint(gA)%32)) & 255
	if aO != gB {
		goto dy
	}
dz:
	kv = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(kv)
	goto ca
dy:
	gC = 256
	if uint32(aO) <= uint32(gC) {
		goto dA
	}
	gD = aO
dB:
	an = aO
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = int32(uint32(an) >> 5)
	if an == gD {
		dK = gE
		goto m
	}
	gF = gz + 160 + gE<<2
	ku = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = ku & base.I32_rotl(int32(-2), an)
	gG = an + 1
	if gB != gG {
		an = gG
		goto dC
	}
	goto dz
dA:
	gD = gC
	goto dB
X:
	kM = *(*int32)(unsafe.Add(a, uint32(c)+268))
	V = c + 200
	kN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = d - kN + 16
	if int32(uint32(aq)>>(uint(g-base.B2i32(7 < uint32(g))+5)%32)) != 0 {
		goto Y
	}
	if 17 <= uint32(g) {
		goto dD
	}
	cU = V + g<<2
	kO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if kO == d {
		goto dE
	}
dF:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hb = -2
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	cX = 1
	*(*int32)(unsafe.Add(a, uint32(cV&hb))) = cW | cV&cX
	*(*int32)(unsafe.Add(a, uint32(cW&hb)+4)) = cV | cW&cX
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	hc = cX << (uint(g) % 32)
	kP = *(*int32)(unsafe.Add(a, uint32(cU)))
	if kP != 0 {
		goto dG
	}
	kR = *(*int32)(unsafe.Add(a, uint32(V)+68))
	hd = kR & int32(int64(hc)^int64(int32(-1)))
dH:
	*(*int32)(unsafe.Add(a, uint32(V)+68)) = hd
	if uint32(aq) < 32 {
		goto Y
	}
	if 8 <= uint32(g) {
		goto dI
	}
dJ:
	aW = 26 - base.I32_clz(aq|1)
	if uint32(g) <= 7 {
		goto dK
	}
	hg = 16
	if uint32(hg) <= uint32(aW) {
		goto dL
	}
	hh = aW
dM:
	hi = hh + 1
	if 2097152 <= uint32(aq) {
		goto dN
	}
	aX = hi
Z:
	hj = V + aX<<2
	aY = *(*int32)(unsafe.Add(a, uint32(hj)))
	if aY == 0 {
		goto dO
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	*(*int32)(unsafe.Add(a, uint32(cY&-2))) = cY&1 | d
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = d
dP:
	*(*int32)(unsafe.Add(a, uint32(hj))) = d
	kS = *(*int32)(unsafe.Add(a, uint32(V)+68))
	*(*int32)(unsafe.Add(a, uint32(V)+68)) = int32(int64(kS) | int64(int32(1)<<(uint(aX)%32)))
Y:
	kT = *(*int32)(unsafe.Add(a, uint32(c)+268))
	hm = kT & 131071
	if hm != 0 {
		goto dQ
	}
	aZ = 17
dR:
	hn = kM & 131071
	if hn != 0 {
		goto dS
	}
	Z = 17
dT:
	if aZ == Z {
		goto i
	}
	cZ = l0 + 184
	if uint32(Z) < 18 {
		goto dU
	}
	m.StepsLeft = b - 1
	Fn10874(m, -1, 18)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	if gH != 1 {
		goto X
	}
	kx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+152))))
	if kx != 0 {
		goto X
	}
	T = c + 200
	ky = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = d - ky + 16
	if int32(uint32(ao)>>(uint(g-base.B2i32(7 < uint32(g))+5)%32)) != 0 {
		goto aa
	}
	if 17 <= uint32(g) {
		goto dV
	}
	cK = T + g<<2
	kz = *(*int32)(unsafe.Add(a, uint32(cK)))
	if kz == d {
		goto dW
	}
dX:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gK = -2
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(cL&gK))) = cM | cL&cN
	*(*int32)(unsafe.Add(a, uint32(cM&gK)+4)) = cL | cM&cN
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	gL = cN << (uint(g) % 32)
	kA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if kA != 0 {
		goto dY
	}
	kC = *(*int32)(unsafe.Add(a, uint32(T)+68))
	gM = kC & int32(int64(gL)^int64(int32(-1)))
dZ:
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = gM
	if uint32(ao) < 32 {
		goto aa
	}
	if 8 <= uint32(g) {
		goto d0
	}
d1:
	aQ = 26 - base.I32_clz(ao|1)
	if uint32(g) <= 7 {
		goto d2
	}
	gP = 16
	if uint32(gP) <= uint32(aQ) {
		goto d3
	}
	gQ = aQ
d4:
	gR = gQ + 1
	if 2097152 <= uint32(ao) {
		goto d5
	}
	aR = gR
ab:
	gS = T + aR<<2
	aS = *(*int32)(unsafe.Add(a, uint32(gS)))
	if aS == 0 {
		goto d6
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	*(*int32)(unsafe.Add(a, uint32(cO&-2))) = cO&1 | d
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = d
d7:
	*(*int32)(unsafe.Add(a, uint32(gS))) = d
	kD = *(*int32)(unsafe.Add(a, uint32(T)+68))
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = int32(int64(kD) | int64(int32(1)<<(uint(aR)%32)))
aa:
	goto i
d5:
	m.StepsLeft = b - 1
	Fn10874(m, gR, 17)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	gU = 17
	m.StepsLeft = b - 1
	Fn10874(m, gU, gU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	if gI&1 != 0 {
		goto d8
	}
	gJ = gI & -2
d9:
	*(*int32)(unsafe.Add(a, uint32(cK))) = gJ
	goto dX
d8:
	gJ = 0
	goto d9
dY:
	kB = *(*int32)(unsafe.Add(a, uint32(T)+68))
	gM = int32(int64(kB) | int64(gL))
	goto dZ
d0:
	if 1044479 < uint32(ao) {
		aR = 16
		goto ab
	}
	goto d1
d2:
	gN = 7
	if uint32(gN) <= uint32(aQ) {
		goto ea
	}
	gO = aQ
eb:
	aR = gO
	goto ab
ea:
	gO = gN
	goto eb
d3:
	gQ = gP
	goto d4
d6:
	gT = d | 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(d))) = gT
	goto d7
cc:
	kE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+152))))
	if kE == 0 {
		goto i
	}
	goto cd
ce:
	gV = 24
	goto cf
cq:
	m.StepsLeft = b - 1
	Fn10874(m, g5, 17)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	g8 = 17
	m.StepsLeft = b - 1
	Fn10874(m, g8, g8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	if gW&1 != 0 {
		goto ec
	}
	gX = gW & -2
ed:
	*(*int32)(unsafe.Add(a, uint32(cP))) = gX
	goto ci
ec:
	gX = 0
	goto ed
cj:
	kJ = *(*int32)(unsafe.Add(a, uint32(U)+68))
	g0 = int32(int64(kJ) | int64(gZ))
	goto ck
cl:
	if 1044479 < uint32(ap) {
		aU = 16
		goto Q
	}
	goto cm
cn:
	g1 = 7
	if uint32(g1) <= uint32(aT) {
		goto ee
	}
	g2 = aT
ef:
	aU = g2
	goto Q
ee:
	g2 = g1
	goto ef
co:
	g4 = g3
	goto cp
cr:
	g7 = d | 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g7
	*(*int32)(unsafe.Add(a, uint32(d))) = g7
	goto cs
dN:
	m.StepsLeft = b - 1
	Fn10874(m, hi, 17)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	hl = 17
	m.StepsLeft = b - 1
	Fn10874(m, hl, hl)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	g9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if g9&1 != 0 {
		goto eg
	}
	ha = g9 & -2
eh:
	*(*int32)(unsafe.Add(a, uint32(cU))) = ha
	goto dF
eg:
	ha = 0
	goto eh
dG:
	kQ = *(*int32)(unsafe.Add(a, uint32(V)+68))
	hd = int32(int64(kQ) | int64(hc))
	goto dH
dI:
	if 1044479 < uint32(aq) {
		aX = 16
		goto Z
	}
	goto dJ
dK:
	he = 7
	if uint32(he) <= uint32(aW) {
		goto ei
	}
	hf = aW
ej:
	aX = hf
	goto Z
ei:
	hf = he
	goto ej
dL:
	hh = hg
	goto dM
dO:
	hk = d | 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hk
	*(*int32)(unsafe.Add(a, uint32(d))) = hk
	goto dP
dQ:
	aZ = base.I32_clz(hm) ^ 31
	goto dR
dS:
	Z = base.I32_clz(hn) ^ 31
	goto dT
ac:
	c9 = cZ + aZ<<2
	aa = *(*int32)(unsafe.Add(a, uint32(c9)))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if k2 != 0 {
		goto ek
	}
	if aa == 0 {
		goto el
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	hy = -2
	db = k3 & hy
	dc = *(*int32)(unsafe.Add(a, uint32(db)+12))
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = db
	*(*int32)(unsafe.Add(a, uint32(dc&hy)+16)) = dc&1 | c
em:
	hz = 76
en:
	hA = hz + cZ
	k4 = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = int32(int64(k4) | int64(int32(1)<<(uint(aZ)%32)))
	goto i
ad:
	*(*int32)(unsafe.Add(a, uint32(ht))) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if hv == 0 {
		goto eo
	}
	c7 = l0 + 260
	kY = *(*int32)(unsafe.Add(a, uint32(hv)+16))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(kY&-2)+157)))
	if kZ != 0 {
		c8 = c7
		goto ae
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = k0 | c6
	goto ac
af:
	kX = *(*int32)(unsafe.Add(a, uint32(c4)))
	ht = c4
	c6 = c5
	hu = kX & (c5 ^ -1)
	goto ad
dU:
	a0 = cZ + Z<<2
	kU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if kU == c {
		goto ep
	}
eq:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hq = -2
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hr = 1
	*(*int32)(unsafe.Add(a, uint32(c0&hq)+12)) = c1 | c0&hr
	*(*int32)(unsafe.Add(a, uint32(c1&hq)+16)) = c0 | c1&hr
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(a0)))
	if hs == 0 {
		goto er
	}
	c2 = int32(1) << (uint(Z) % 32)
	c3 = l0 + 256
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+157)))
	if kV == 0 {
		c4 = c3
		c5 = c2
		goto af
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c3)))
	ht = c3
	c6 = c2
	hu = int32(int64(kW) | int64(c2))
	goto ad
ep:
	ho = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ho&1 != 0 {
		goto es
	}
	hp = ho & -2
et:
	*(*int32)(unsafe.Add(a, uint32(a0))) = hp
	goto eq
es:
	hp = 0
	goto et
er:
	c4 = l0 + 256
	c5 = int32(1) << (uint(Z) % 32)
	goto af
ae:
	k1 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = k1 & (c6 ^ -1)
	goto ac
eo:
	c8 = l0 + 260
	goto ae
ek:
	if aa == 0 {
		goto eu
	}
	da = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	*(*int32)(unsafe.Add(a, uint32(da&-2)+12)) = da&1 | c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = da
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = c
ev:
	*(*int32)(unsafe.Add(a, uint32(c9))) = c
	hz = 72
	goto en
eu:
	hw = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hw
	goto ev
el:
	hx = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hx
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hx
	*(*int32)(unsafe.Add(a, uint32(c9))) = c
	goto em
ct:
	k9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)+152))))
	hF = base.B2i32(k9 == 0)
	goto cu
cv:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	hG = lb + aP
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33]))) = hG
	lc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	if uint32(hG) <= uint32(lc<<3) {
		l = l1
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	ld = *(*int32)(unsafe.Add(a, uint32(hH)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)+968))
	if le == 3 {
		goto ag
	}
	lf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	if lf != 99 {
		goto ag
	}
	lg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48]))) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	df = lh - 1
	hI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	if uint32(hI) <= uint32(df) {
		goto ew
	}
	li = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	lj = *(*int32)(unsafe.Add(a, uint32(li+df<<2)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46]))) = 32
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47]))) = lj - -1048576
	lk = *(*int32)(unsafe.Add(a, uint32(hH)))
	dg = *(*int32)(unsafe.Add(a, uint32(lk)+68))
	ll = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dg)+1260)), base.Ui32(int32(1))))
	lm = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dg)+1276)), uint32(lm))
	m.StepsLeft = b - 1
	Fn7353(m, dg)
	a = m.M
	b = m.StepsLeft
ag:
	l = l1
	goto a
ew:
	m.StepsLeft = b - 1
	Fn10874(m, df, hI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	lq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dh)+56)), base.Ui32(aP)))
	goto cx
cy:
	di = ls
	goto cz
cA:
	lt = 5
	lu = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(lu+172)))
	lv = *(*int32)(unsafe.Add(a, uint32(dj)+112))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+968))
	if lw != 0 {
		goto z
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	hL = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+2349)) = uint16(hL)
	hM = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2348)) = uint8(hM)
	*(*uint8)(unsafe.Add(a, uint32(i)+2351)) = uint8(hL)
	*(*int64)(unsafe.Add(a, uint32(i)+2340)) = base.I64_extend_i32_u(hJ) | base.I64_extend_i32_u(di)<<32
	if lx == hM {
		goto ex
	}
	lO = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2316)) = uint8(lO)
	lP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if lP != 99 {
		goto z
	}
ey:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+3196)), uint32(lt))
	lQ = *(*int32)(unsafe.Add(a, uint32(i)))
	do = *(*int32)(unsafe.Add(a, uint32(lQ)+68))
	lR = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(do)+1260)), base.Ui32(int32(2))))
	lS = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(do)+1276)), uint32(lS))
	m.StepsLeft = b - 1
	Fn7353(m, do)
	a = m.M
	b = m.StepsLeft
z:
	l = l1
	goto a
ex:
	ly = *(*int32)(unsafe.Add(a, uint32(i)))
	dk = *(*int32)(unsafe.Add(a, uint32(ly)+68))
	if dk != dj {
		goto ah
	}
	lz = *(*int32)(unsafe.Add(a, uint32(dj)+112))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+968))
	if lA&-2 == 2 {
		goto ah
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dk)+112))
	hN = 1
	*(*uint8)(unsafe.Add(a, uint32(lB)+3668)) = uint8(hN)
	a1 = *(*int32)(unsafe.Add(a, uint32(dk)+112))
	lC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(a1)+4020)), base.Ui32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(a1)+944))
	if hO == 0 {
		goto ai
	}
	dl = *(*int32)(unsafe.Add(a, uint32(a1)+940))
	hP = hO << 2
	dm = hP - 4
	hQ = 28
	if dm&hQ != hQ {
		goto ez
	}
	hV = dl
eA:
	if uint32(dm) < 28 {
		goto ai
	}
	t = hV
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lE = *(*int32)(unsafe.Add(a, uint32(t)))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(lE)+2316)) = uint8(L)
	lF = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*uint8)(unsafe.Add(a, uint32(lF)+2316)) = uint8(L)
	lG = *(*int32)(unsafe.Add(a, uint32(t+8)))
	*(*uint8)(unsafe.Add(a, uint32(lG)+2316)) = uint8(L)
	lH = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*uint8)(unsafe.Add(a, uint32(lH)+2316)) = uint8(L)
	lI = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*uint8)(unsafe.Add(a, uint32(lI)+2316)) = uint8(L)
	lJ = *(*int32)(unsafe.Add(a, uint32(t+20)))
	*(*uint8)(unsafe.Add(a, uint32(lJ)+2316)) = uint8(L)
	lK = *(*int32)(unsafe.Add(a, uint32(t+24)))
	*(*uint8)(unsafe.Add(a, uint32(lK)+2316)) = uint8(L)
	lL = *(*int32)(unsafe.Add(a, uint32(t+28)))
	*(*uint8)(unsafe.Add(a, uint32(lL)+2316)) = uint8(L)
	hW = t + 32
	if hW != dl+hP {
		t = hW
		goto eB
	}
ai:
	lM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a1)+4020)), base.Ui32(int32(1))))
	lN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if lN == 99 {
		goto ey
	}
	goto z
ah:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	dn = dl
	hR = 0 - (int32(uint32(dm)>>2)+1)&7
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dn)))
	hS = 1
	*(*uint8)(unsafe.Add(a, uint32(lD)+2316)) = uint8(hS)
	hT = dn + 4
	hU = hR + hS
	if hU != 0 {
		dn = hT
		hR = hU
		goto eC
	}
	hV = hT
	goto eA
cB:
	dp = lT
	goto cC
cD:
	lZ = *(*int32)(unsafe.Add(a, uint32(i)))
	dr = *(*int32)(unsafe.Add(a, uint32(lZ)+68))
	if dr != dq {
		goto aj
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(dq)+112))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+968))
	if l5&-2 == 2 {
		goto aj
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(dr)+112))
	h1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+3668)) = uint8(h1)
	a2 = *(*int32)(unsafe.Add(a, uint32(dr)+112))
	l7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(a2)+4020)), base.Ui32(h1)))
	h2 = *(*int32)(unsafe.Add(a, uint32(a2)+944))
	if h2 == 0 {
		goto ak
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a2)+940))
	h3 = h2 << 2
	dt = h3 - 4
	h4 = 28
	if dt&h4 != h4 {
		goto eD
	}
	h9 = ds
eE:
	if uint32(dt) < 28 {
		goto ak
	}
	u = h9
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(u)))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+2316)) = uint8(N)
	ma = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*uint8)(unsafe.Add(a, uint32(ma)+2316)) = uint8(N)
	mb = *(*int32)(unsafe.Add(a, uint32(u+8)))
	*(*uint8)(unsafe.Add(a, uint32(mb)+2316)) = uint8(N)
	mc = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*uint8)(unsafe.Add(a, uint32(mc)+2316)) = uint8(N)
	md = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*uint8)(unsafe.Add(a, uint32(md)+2316)) = uint8(N)
	me = *(*int32)(unsafe.Add(a, uint32(u+20)))
	*(*uint8)(unsafe.Add(a, uint32(me)+2316)) = uint8(N)
	mf = *(*int32)(unsafe.Add(a, uint32(u+24)))
	*(*uint8)(unsafe.Add(a, uint32(mf)+2316)) = uint8(N)
	mg = *(*int32)(unsafe.Add(a, uint32(u+28)))
	*(*uint8)(unsafe.Add(a, uint32(mg)+2316)) = uint8(N)
	ia = u + 32
	if ia != ds+h3 {
		u = ia
		goto eF
	}
ak:
	mh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a2)+4020)), base.Ui32(int32(1))))
	mi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if mi == 99 {
		goto cE
	}
	goto y
aj:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	du = ds
	h5 = 0 - (int32(uint32(dt)>>2)+1)&7
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(du)))
	h6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l8)+2316)) = uint8(h6)
	h7 = du + 4
	h8 = h5 + h6
	if h8 != 0 {
		du = h7
		h5 = h8
		goto eG
	}
	h9 = h7
	goto eE
aA:
	dx = dw
	dy = ib + ie + 260
eH:
	P++
	if P&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dx == 31 {
		il = 1024
		goto aC
	}
	ih = dx + 1
	mp = 0
	ii = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dy)))))
	if ii == mp {
		dx = ih
		dy = dy + 4
		goto eH
	}
	ij = ih
	ik = ii
	goto aB
A:
	if as == 0 {
		goto eI
	}
	if uint32(r) < uint32(h) {
		goto eJ
	}
	dE = h
eK:
	if dE != 0 {
		goto eL
	}
eM:
	if ad == 0 {
		goto eN
	}
	mD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1&-1048576|int32(uint32(l1)>>17)&4)+192))))
	if int32(uint32(mD)>>(uint(int32(uint32(l1)>>14))%32))&1 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn3417(m, l0, l1)
	a = m.M
	b = m.StepsLeft
al:
	l = as
	goto a
aD:
	m.StepsLeft = b - 1
	mq = Fn3407(m, l0, h, l3, 0)
	a = m.M
	b = m.StepsLeft
	as = mq
	goto A
aE:
	m.StepsLeft = b - 1
	mr = Fn3408(m, l0, h, l3, 0)
	a = m.M
	b = m.StepsLeft
	as = mr
	goto A
am:
	as = iC
	goto A
aF:
	m.StepsLeft = b - 1
	io = Fn3410(m, l0, ab, im, l3)
	a = m.M
	b = m.StepsLeft
	if io == 0 {
		iC = 0
		goto am
	}
	ar = io
	goto aG
B:
	iC = ar
	goto am
aH:
	mt = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dz+iv<<2)+84)), base.Ui32(int32(1)<<(uint(dA)%32))))
	if l3 != 0 {
		goto eO
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mx = 48
	my = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ix)+48))))
	mz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ix)+48)), base.Ui32(ab)))
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	mA = *(*int32)(unsafe.Add(a, uint32(dB)+136))
	if mA != 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	iy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+48))))
	mB = *(*int32)(unsafe.Add(a, uint32(O)+60))
	iz = *(*int32)(unsafe.Add(a, uint32(O)+68))
	if iz == -1 {
		goto eP
	}
	dC = iz
eQ:
	if uint32(dC) <= uint32(iy) {
		goto eR
	}
	iA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+72))))
	mC = *(*int32)(unsafe.Add(a, uint32(O)+84))
	iB = *(*int32)(unsafe.Add(a, uint32(O)+92))
	if iB == -1 {
		goto eS
	}
	dD = iB
eT:
	if uint32(iA) < uint32(dD) {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3485(m, dB, O, 29, iA, dD)
	a = m.M
	b = m.StepsLeft
C:
	goto B
eO:
	mu = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dz+ip)+116)), base.Ui32(iu)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	mv = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[33])))
	iw = mv + ab
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[33]))) = iw
	mw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[34])))
	if uint32(iw) <= uint32(mw<<3) {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3683(m, a3+4992)
	a = m.M
	b = m.StepsLeft
	goto B
eP:
	dC = mB
	goto eQ
eR:
	m.StepsLeft = b - 1
	Fn3485(m, dB, O, 5, iy, dC)
	a = m.M
	b = m.StepsLeft
	goto B
eS:
	dD = mC
	goto eT
eI:
	l = 0
	goto a
eJ:
	dE = r
	goto eK
eL:
	base.MemoryCopy(m, as, l1, dE)
	goto eM
eN:
	m.StepsLeft = b - 1
	Fn3416(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto al
aN:
	iJ = 0
	goto aO
aQ:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aR
aI:
	iP = 0
	goto aJ
aL:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aM
}
func Fn4942(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hU, c, dO, hV, aK, d, hW, hX, hY, dP, dQ, dR, dS, dT, aL, bB int32
	var hZ, dU, h0, bC, dV, h1, bD, h2, h3, bE, h4, bF, dW, bG, h5, bH int32
	var dX, bI, h6, h7, h8, bJ, h9, ia, aM, ib, ic, dY, id, bK, bL, ie int32
	var ig, ih, aN, ii, ij, ik, aO, il, im, bM, dZ, bN, in, io, ip, bO int32
	var iq, ir, aP, is, it, d0, iu, aQ, iv, iw, ix, d1, d2, bP, iy, iz int32
	var iA, d3, iB, B, x, d4, iC, g, aR, aS, bQ, d5, bR, O, iD, d6 int32
	var iE, iF, aT, J, aU, bS, iG, bT, bU, iH, iI, iJ, iK, iL, iM, iN int32
	var iO, aV, bV, iP, ae, bW, d7, t, i, iQ, y, iR, iS, iT, bX, bY int32
	var bZ, iU, iV, iW, d8, d9, ea, eb, ec, C, iX, P, D, b0, aW, ed int32
	var b1, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, ee, b2, ef, af, i8 int32
	var i9, b3, ag, aX, eg, b4, ja, jb, jc, jd, je, jf, jg, jh, ji, jj int32
	var eh, ah, jk, jl, ei, ej, b5, jm, b6, b7, jn, jo, jp, jq, jr, js int32
	var jt, ju, aY, b8, jv, b9, ca, jw, u, j, jx, z, jy, jz, jA, cb int32
	var cc, cd, jB, jC, jD, ek, ce, el, cf, em, en, E, jE, Q, F, cg int32
	var aZ, eo, ch, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, ep, ci, eq int32
	var ai, jP, jQ, cj, aj, a0, er, ck, jR, jS, jT, jU, jV, jW, jX, jY int32
	var jZ, j0, es, ak, j1, j2, et, eu, j3, cl, a1, cm, al, j4, ev, j5 int32
	var G, v, j6, A, j7, j8, j9, cn, co, cp, ka, kb, kc, ew, cq, kd int32
	var ex, ey, ke, a2, ez, kf, eA, eB, h, R, K, eC, eD, kg, kh, eE int32
	var eF, cr, eG, cs, ki, eH, eI, kj, am, eJ, kk, kl, eK, e, q, km int32
	var a3, eL, kn, ko, kp, kq, kr, eM, ks, kt, eN, ku, kv, eO, ct, a4 int32
	var kw, cu, cv, cw, eP, eQ, eR, eS, kx, eT, ky, kz, kA, kB, kC, eU int32
	var kD, kE, kF, kG, kH, L, kI, eV, eW, kJ, eX, cx, kK, kL, kM, kN int32
	var kO, kP, kQ, a5, cy, an, cz, N, kR, a6, cA, eY, kS, S, ao, a7 int32
	var eZ, cB, kT, kU, kV, kW, kX, kY, kZ, k0, k1, e0, ap, k2, k3, e1 int32
	var k4, cC, k5, f, k6, e2, k7, k, e3, cD, e4, e5, e6, k8, a8, a9 int32
	var cE, e7, H, aq, ar, e8, e9, as, T, fa, l, k9, la, lb, at, fb int32
	var cF, fc, ba, fd, fe, ff, fg, cG, fh, fi, fj, lc, fk, fl, fm, fn int32
	var fo, cH, cI, cJ, fp, ld, fq, fr, fs, cK, cL, ft, le, lf, fu, fv int32
	var lg, lh, bb, li, r, fw, lj, fx, bc, fy, lk, cM, fz, ll, fA, fB int32
	var fC, lm, cN, fD, ln, fE, fF, lo, lp, lq, lr, ls, fG, fH, fI, fJ int32
	var lt, U, au, V, fK, cO, lu, lv, lw, lx, ly, lz, lA, lB, lC, cP int32
	var fL, n, lD, lE, lF, av, fM, cQ, fN, bd, fO, fP, fQ, fR, cR, fS int32
	var fT, fU, lG, fV, fW, fX, fY, fZ, cS, cT, cU, f0, lH, f1, f2, f3 int32
	var cV, cW, f4, lI, lJ, f5, f6, lK, lL, be, lM, f7, f8, lN, aw, W int32
	var f9, o, lO, lP, lQ, ax, ga, cX, gb, bf, gc, gd, ge, gf, cY, gg int32
	var gh, gi, lR, gj, gk, gl, gm, gn, cZ, c0, c1, gp, lS, gq, gr, gs int32
	var c2, c3, gt, lT, lU, gu, gv, lV, lW, bg, lX, s, gw, lY, gx, bh int32
	var gy, lZ, c4, gz, l2, gA, gB, gC, l3, c5, gD, l4, gE, gF, l5, l6 int32
	var l7, l8, l9, gG, gH, c6, gI, gJ, ma, X, ay, Y, gK, c7, mb, mc int32
	var md, me, mf, mg, mh, mi, mj, c8, gL, p, mk, ml, mm, az, gM, c9 int32
	var gN, bi, gO, gP, gQ, gR, da, gS, gT, gU, mn, gV, gW, gX, gY, gZ int32
	var db, dc, dd, g0, mo, g1, g2, g3, de, df, g4, mp, mq, g5, g6, mr int32
	var ms, bj, mt, g7, mu, dg, Z, mv, g8, mw, g9, ha, dh, hb, mx, hc int32
	var bk, di, hd, he, my, hf, dj, mz, bl, hg, hh, hi, mA, mB, mC, mD int32
	var mE, hj, hk, mF, dk, mG, mH, mI, dl, aA, hl, hm, hn, mJ, ho, dm int32
	var hp, dn, do, hq, dp, mK, hr, hs, mL, mM, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, ht, mV, mW, hu, mX, bm, mY, mZ, hv, m0, hw, dq, m1, dr int32
	var hx, aB, m2, aa, aC, bn, m3, ds, m4, m5, m6, m7, m8, m9, na, nb int32
	var nc, nd, dt, ne, aD, nf, ng, du, nh, dv, hy, ni, aE, nj, ab, w int32
	var bo, nk, dw, nl, nm, nn, no, np, nq, nr, ns, nt, nu, dx, dy, nv int32
	var aF, nw, nx, aG, ny, hz, hA, bp, nz, ac, I, dz, bq, hB, dA, nA int32
	var nB, nC, nD, nE, nF, nG, nH, nI, nJ, hC, dB, hD, aH, nK, nL, dC int32
	var aI, br, hE, dD, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, hF, aJ int32
	var nW, nX, hG, dE, nY, hH, nZ, hI, hJ, bs, n0, n1, n2, n3, bt, bu int32
	var n4, n5, n6, dF, bv, hK, dG, n7, dH, bw, hL, dI, n8, dJ, n9, oa int64
	var hM, dK, bx, hN, dL, by, hO, hP, bz, hQ, hR, ob, oc, od, oe, of int64
	var hS, og, ad, dM, bA, hT, dN int64
	_, _, _, _, _ = kF, li, lM, lX, mt
	hU = m.G0
	c = hU - 272
	m.G0 = c
	dO = 1
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if hV == dO {
		bt = c
		bu = dO
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	hW = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if hW == 7 {
		goto as
	}
	dP = aK
at:
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+64))
	if dS != 0 {
		goto au
	}
av:
	h0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	bC = *(*int32)(unsafe.Add(a, uint32(h0)+12))
	dV = bC & 3
	if uint32(dV) < 2 {
		goto aw
	}
	if dV-3 != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8609162
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8620556
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = bt + 272
	m.StepsLeft = b
	return bu
as:
	hX = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+120))
	dP = hY + 20
	goto at
I:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	if n0 == 0 {
		goto az
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n2 != n3-1 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bs
	bt = hJ
	bu = 1
	goto r
J:
	bp = c + 136
	nz = m.G0
	ac = nz - 16
	m.G0 = ac
	I = *(*int32)(unsafe.Add(a, uint32(bp)+32))
	if I == 0 {
		goto e
	}
	dz = c + 168
	bq = I & -1048576
	hB = *(*int32)(unsafe.Add(a, uint32(bq)))
	if hB == 0 {
		goto aC
	}
	aH = hB
aD:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = dz
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+273)))
	if nK != 1 {
		goto e
	}
	nL = *(*int32)(unsafe.Add(a, uint32(aH)+156))
	if dz == nL {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn1413(m, aH+128, ac+8)
	a = m.M
	b = m.StepsLeft
e:
	bA = *(*int64)(unsafe.Add(a, uint32(bp)+24))
	if uint64(bA) < 18446743571198377984 {
		goto f
	}
	dC = c + 160
	aI = base.I32_wrap_i64(bA)
	br = aI & -1048576
	hE = *(*int32)(unsafe.Add(a, uint32(br)))
	if hE == 0 {
		goto aF
	}
	aJ = hE
aG:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dC
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+273)))
	if nW != 1 {
		goto f
	}
	nX = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	if dC == nX {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1413(m, aJ, ac+12)
	a = m.M
	b = m.StepsLeft
f:
	hG = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	if hG != 0 {
		goto aI
	}
aJ:
	m.G0 = ac + 16
	dE = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bL
	if bL != 0 {
		goto aK
	}
	hH = 0
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = hH
	if dE != 0 {
		goto aM
	}
aN:
	hI = 0
	if hz == hI {
		bt = c
		bu = hI
		goto r
	}
	hJ = c
	bs = hA
	goto I
n:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if 3 <= uint32(ny) {
		goto aA
	}
	hz = aG
	hA = h
	goto J
v:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if mZ != 0 {
		goto aB
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	m0 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(m0)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = hv
	hw = 0
	if hv < 2 {
		aG = hw
		goto n
	}
	dq = d + 1104
	m1 = *(*int32)(unsafe.Add(a, uint32(d)+1104))
	if dq == m1 {
		goto aO
	}
aP:
	aB = h + 24
	m2 = m.G0
	aa = m2 - 16
	m.G0 = aa
	ad = *(*int64)(unsafe.Add(a, uint32(aB)))
	if uint64(ad) < 18446743571198377984 {
		goto o
	}
	aC = base.I32_wrap_i64(ad)
	bn = aC & -1048576
	m3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if m3 != 0 {
		goto o
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bn)+32))
	m4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ds)+8))))
	if m4 == 0 {
		goto o
	}
	m5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn+int32(uint32(aC)>>6)&16380-192)))))
	if int32(uint32(m5)>>(uint(int32(uint32(aC)>>3))%32))&1 != 0 {
		goto o
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+16)))
	if m6 == 1 {
		goto aQ
	}
aR:
	nb = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(aC&-4096)+4)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, nb, aC, nd)
	a = m.M
	b = m.StepsLeft
o:
	dM = *(*int64)(unsafe.Add(a, uint32(d+1120)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = dM
	if uint64(dM) < 18446743571198377984 {
		goto K
	}
	dt = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dM)&-1048576)))
	if dt == 0 {
		goto K
	}
	if 18446743571198377984 <= uint64(ad) {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aB
	m.StepsLeft = b - 1
	Fn1422(m, dt, dt, aa+8, 19)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = aa + 16
	du = d + 1128
	nh = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if du == nh {
		goto aU
	}
aV:
	ni = *(*int32)(unsafe.Add(a, uint32(d)+1140))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = ni
	aE = h + 32
	nj = m.G0
	ab = nj - 16
	m.G0 = ab
	w = *(*int32)(unsafe.Add(a, uint32(aE)))
	if w == 0 {
		goto p
	}
	bo = w & -1048576
	nk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if nk != 0 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bo)+32))
	nl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dw)+8))))
	if nl == 0 {
		goto p
	}
	nm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(nm)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto p
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+16)))
	if nn == 1 {
		goto aW
	}
aX:
	ns = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	nu = *(*int32)(unsafe.Add(a, uint32(nt<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, ns, w, nu)
	a = m.M
	b = m.StepsLeft
p:
	dx = *(*int32)(unsafe.Add(a, uint32(c+176)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = dx
	if dx == 0 {
		goto L
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx&-1048576)))
	if dy == 0 {
		goto L
	}
	if w != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aE
	m.StepsLeft = b - 1
	Fn1422(m, dy, dy+128, ab+8, 20)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = ab + 16
	aG = hw
	goto n
w:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ie = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	aN = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(aN)+792))
	*(*int32)(unsafe.Add(a, uint32(aN)+792)) = ii + 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aN
	ij = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ik != 0 {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	il = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	bM = *(*int32)(unsafe.Add(a, uint32(im)+12))
	dZ = bM & 3
	if 2 <= uint32(dZ) {
		goto a0
	}
	bO = bM & -4
	iq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bO)))))
	if iq&1 != 0 {
		goto a1
	}
	aP = bO
a2:
	is = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)))))
	if is&1 != 0 {
		goto a3
	}
	d0 = aP
a4:
	iu = *(*int32)(unsafe.Add(a, uint32(d0+32)))
	aQ = iu
N:
	iv = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	if iv == 0 {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8581281
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8452146, c)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = aQ
	n5 = *(*int64)(unsafe.Add(a, uint32(aO)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = n5
	d1 = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = d1
	m.StepsLeft = b - 1
	Fn4917(m, d, c+176, 0, 1)
	a = m.M
	b = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if d1 == d2 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, d2)
	a = m.M
	b = m.StepsLeft
M:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if iy == 7 {
		goto a7
	}
	d3 = bP
a8:
	iB = *(*int32)(unsafe.Add(a, uint32(d3)))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = iB
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = B
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+64))
	iC = *(*int32)(unsafe.Add(a, uint32(x)+72))
	if d4 == iC {
		goto a9
	}
	ev = d4
ba:
	j5 = *(*int32)(unsafe.Add(a, uint32(x)+60))
	G = j5 + ev*40
	v = c + 136
	j6 = m.G0
	A = j6 - 16
	m.G0 = A
	j7 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j8
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(j9)
	n8 = *(*int64)(unsafe.Add(a, uint32(v)+12))
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = n8
	dJ = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = dJ
	if uint64(dJ) < 18446743571198377984 {
		goto O
	}
	cn = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dJ)&-1048576)))
	if cn == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = G + 24
	m.StepsLeft = b - 1
	Fn1422(m, cn, cn, A+8, 19)
	a = m.M
	b = m.StepsLeft
O:
	co = *(*int32)(unsafe.Add(a, uint32(v)+32))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = co
	if co == 0 {
		goto P
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co&-1048576)))
	if cp == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = G + 32
	m.StepsLeft = b - 1
	Fn1422(m, cp, cp+128, A+8, 20)
	a = m.M
	b = m.StepsLeft
P:
	ka = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(ka)
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if kb != 0 {
		goto bb
	}
bc:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = -523986010112
	ew = A + 8
	m.StepsLeft = b - 1
	Fn1436(m, c+160, ew)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	m.StepsLeft = b - 1
	Fn1585(m, c+168, ew)
	a = m.M
	b = m.StepsLeft
	m.G0 = A + 16
	cq = 1
	kd = *(*int32)(unsafe.Add(a, uint32(x)+64))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = kd + cq
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+64))
	if ey == 0 {
		h = B
		goto Q
	}
	ke = *(*int32)(unsafe.Add(a, uint32(ex)+60))
	a2 = ke
	ez = ey * 40
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	if dQ == kf {
		goto be
	}
	eA = 40
	eB = ez - eA
	if eB != 0 {
		a2 = a2 + eA
		ez = eB
		goto bd
	}
	h = B
Q:
	R = c + 116
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eC = m.G0
	eD = eC + -64
	m.G0 = eD
	kg = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if kg != 7 {
		goto bf
	}
	kj = *(*int32)(unsafe.Add(a, uint32(K)+24))
	am = *(*int32)(unsafe.Add(a, uint32(kj)+120))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	*(*uint8)(unsafe.Add(a, uint32(R)+16)) = uint8(eJ)
	switch eJ {
	case 0:
		goto x
	case 1:
		goto bg
	case 2:
		goto bh
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	bJ = bC & -4
	h9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bJ)))))
	if h9&1 != 0 {
		goto bi
	}
	aM = bJ
bj:
	ib = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	if ib&1 != 0 {
		goto bk
	}
	dY = aM
bl:
	id = *(*int32)(unsafe.Add(a, uint32(dY+32)))
	bK = id
	goto w
ax:
	bI = bC & -4
	h6 = 0
	h7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bI)))))
	if h7&1 == h6 {
		bK = bI
		goto w
	}
	h8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bI)))))
	bK = h8 & -8
	goto w
bm:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(bB+16))))
	if h1 == 0 {
		hJ = c
		bs = bB
		goto I
	}
	bD = aL + dT
	h2 = *(*int32)(unsafe.Add(a, uint32(bD+32)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = h3
	bE = d + 1104
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+1104))
	if bE == h4 {
		goto bn
	}
bo:
	n4 = *(*int64)(unsafe.Add(a, uint32(bD+24)))
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = n4
	bG = d + 1128
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if bG == h5 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = h2
	bt = c
	bu = 0
	goto r
au:
	dT = *(*int32)(unsafe.Add(a, uint32(dR)+60))
	aL = 0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = aL + dT
	hZ = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	if hZ == dQ {
		goto bm
	}
	dU = aL + 40
	if dS*40 != dU {
		aL = dU
		goto br
	}
	goto av
bn:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	bF = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = bF + 3936
	dW = *(*int32)(unsafe.Add(a, uint32(bF)+3940))
	*(*int32)(unsafe.Add(a, uint32(d)+1108)) = dW
	*(*int32)(unsafe.Add(a, uint32(dW))) = bE
	*(*int32)(unsafe.Add(a, uint32(bF)+3940)) = bE
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = bH + 3816
	dX = *(*int32)(unsafe.Add(a, uint32(bH)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = dX
	*(*int32)(unsafe.Add(a, uint32(dX))) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+3820)) = bG
	goto bq
bi:
	ia = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bJ)))))
	aM = ia & -8
	goto bj
bk:
	ic = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	dY = ic & -8
	goto bl
bs:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8589419
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if dZ == 3 {
		goto bs
	}
	bN = bM & -4
	in = 0
	io = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bN)))))
	if io&1 == in {
		aQ = bN
		goto N
	}
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bN)))))
	aQ = ip & -8
	goto N
a1:
	ir = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bO)))))
	aP = ir & -8
	goto a2
a3:
	it = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)))))
	d0 = it & -8
	goto a4
a5:
	iw = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(iw&-4)+28))
	if ix != aO {
		goto bt
	}
	goto a6
a7:
	iz = *(*int32)(unsafe.Add(a, uint32(bP)+24))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+120))
	d3 = iA + 20
	goto a8
a9:
	g = x + 56
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aR == x+80 {
		goto bu
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aS == 0 {
		goto bv
	}
	if uint32(aS) <= 26843545 {
		goto bw
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if bR&1 != 0 {
		goto bx
	}
	iF = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+74)) = uint8(iF)
	al = 0
s:
	if al == 0 {
		goto by
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(x)+64))
	ev = j4
	goto ba
y:
	J = aT * 40
	m.StepsLeft = b - 1
	aU = Fn1061(m, J)
	a = m.M
	b = m.StepsLeft
	if x+80 == aR {
		goto bz
	}
	if aU == 0 {
		goto bA
	}
	b9 = aU
	ca = aR
bB:
	jw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if jw == 0 {
		cl = ca
		goto R
	}
	u = b9
	j = ca
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = m.G0
	z = jx - 16
	m.G0 = z
	jy = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = jz
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(jA)
	n7 = *(*int64)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = n7
	dH = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dH
	if uint64(dH) < 18446743571198377984 {
		goto S
	}
	cb = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dH)&-1048576)))
	if cb == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u + 24
	m.StepsLeft = b - 1
	Fn1422(m, cb, cb, z+8, 19)
	a = m.M
	b = m.StepsLeft
S:
	cc = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = cc
	if cc == 0 {
		goto T
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc&-1048576)))
	if cd == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u + 32
	m.StepsLeft = b - 1
	Fn1422(m, cd, cd+128, z+8, 20)
	a = m.M
	b = m.StepsLeft
T:
	jB = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(jB)
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if jC != 0 {
		goto bD
	}
bE:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = -523986010112
	ek = z + 8
	m.StepsLeft = b - 1
	Fn1436(m, j+24, ek)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	m.StepsLeft = b - 1
	Fn1585(m, j+32, ek)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + 16
	ce = 40
	el = j + ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	em = *(*int32)(unsafe.Add(a, uint32(g)+8))
	en = cf + em*ce
	if uint32(el) < uint32(en) {
		u = u + ce
		j = el
		goto bC
	}
	if em == 0 {
		goto bF
	}
	E = cf
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = m.G0
	Q = jE - 16
	m.G0 = Q
	F = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if F == 0 {
		goto i
	}
	cg = E + 32
	aZ = F & -1048576
	eo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eo == 0 {
		goto bH
	}
	ai = eo
bI:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cg
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+273)))
	if jP != 1 {
		goto i
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ai)+156))
	if cg == jQ {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn1413(m, ai+128, Q+8)
	a = m.M
	b = m.StepsLeft
i:
	bw = *(*int64)(unsafe.Add(a, uint32(E)+24))
	if uint64(bw) < 18446743571198377984 {
		goto j
	}
	cj = E + 24
	aj = base.I32_wrap_i64(bw)
	a0 = aj & -1048576
	er = *(*int32)(unsafe.Add(a, uint32(a0)))
	if er == 0 {
		goto bK
	}
	ak = er
bL:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cj
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+273)))
	if j1 != 1 {
		goto j
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	if cj == j2 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn1413(m, ak, Q+12)
	a = m.M
	b = m.StepsLeft
j:
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	if et != 0 {
		goto bN
	}
bO:
	m.G0 = Q + 16
	eu = E + 40
	if uint32(eu) < uint32(en) {
		E = eu
		goto bG
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cl = j3
R:
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
	a1 = b9
z:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a1
	cm = 1
U:
	al = cm
	goto s
bu:
	aT = 3
	goto y
bv:
	aT = 1
	goto y
bw:
	bQ = 1
	d5 = aS * 80
	aT = aS<<(uint(bQ)%32) | base.B2i32(39 < uint32(bQ<<(uint(0-base.I32_clz(d5-bQ))%32)-d5))
	goto y
bx:
	O = bR & -2
	if O != 0 {
		goto bP
	}
bQ:
	al = 0
	goto s
bP:
	iD = *(*int32)(unsafe.Add(a, uint32(O)+160))
	d6 = 1
	*(*int32)(unsafe.Add(a, uint32(O)+160)) = iD + d6
	m.StepsLeft = b - 1
	Fn1069(m, O, 129, 0)
	a = m.M
	b = m.StepsLeft
	iE = *(*int32)(unsafe.Add(a, uint32(O)+160))
	*(*int32)(unsafe.Add(a, uint32(O)+160)) = iE - d6
	goto bQ
bz:
	if aU == 0 {
		goto bR
	}
	ae = aU
	bW = aR
bS:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d7 == 0 {
		a1 = ae
		goto z
	}
	t = ae
	i = bW
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = m.G0
	y = iQ - 16
	m.G0 = y
	iR = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = iS
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(iT)
	n6 = *(*int64)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = n6
	dF = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = dF
	if uint64(dF) < 18446743571198377984 {
		goto V
	}
	bX = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dF)&-1048576)))
	if bX == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = t + 24
	m.StepsLeft = b - 1
	Fn1422(m, bX, bX, y+8, 19)
	a = m.M
	b = m.StepsLeft
V:
	bY = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = bY
	if bY == 0 {
		goto W
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bY&-1048576)))
	if bZ == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = t + 32
	m.StepsLeft = b - 1
	Fn1422(m, bZ, bZ+128, y+8, 20)
	a = m.M
	b = m.StepsLeft
W:
	iU = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(iU)
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if iV != 0 {
		goto bU
	}
bV:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = -523986010112
	d8 = y + 8
	m.StepsLeft = b - 1
	Fn1436(m, i+24, d8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	m.StepsLeft = b - 1
	Fn1585(m, i+32, d8)
	a = m.M
	b = m.StepsLeft
	m.G0 = y + 16
	d9 = 40
	ea = i + d9
	if uint32(ea) < uint32(bW+d7*40) {
		t = t + d9
		i = ea
		goto bT
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eb == 0 {
		a1 = ae
		goto z
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = ec
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = m.G0
	P = iX - 16
	m.G0 = P
	D = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if D == 0 {
		goto k
	}
	b0 = C + 32
	aW = D & -1048576
	ed = *(*int32)(unsafe.Add(a, uint32(aW)))
	if ed == 0 {
		goto bX
	}
	af = ed
bY:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b0
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+273)))
	if i8 != 1 {
		goto k
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(af)+156))
	if b0 == i9 {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn1413(m, af+128, P+8)
	a = m.M
	b = m.StepsLeft
k:
	bv = *(*int64)(unsafe.Add(a, uint32(C)+24))
	if uint64(bv) < 18446743571198377984 {
		goto l
	}
	b3 = C + 24
	ag = base.I32_wrap_i64(bv)
	aX = ag & -1048576
	eg = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eg == 0 {
		goto b0
	}
	ah = eg
b1:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b3
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+273)))
	if jk != 1 {
		goto l
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	if b3 == jl {
		goto b2
	}
	m.StepsLeft = b - 1
	Fn1413(m, ah, P+12)
	a = m.M
	b = m.StepsLeft
l:
	ei = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	if ei != 0 {
		goto b3
	}
b4:
	m.G0 = P + 16
	ej = C + 40
	if uint32(ej) < uint32(ec+eb*40) {
		C = ej
		goto bW
	}
	a1 = ae
	goto z
bR:
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if bS&1 == 0 {
		goto b5
	}
	bT = 0
	bU = bS & -2
	iH = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI+172)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+112))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+968))
	if iL != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3511(m, iH+832)
	a = m.M
	b = m.StepsLeft
	switch bT {
	case 0:
		goto b6
	case 1:
		goto b7
	case 2:
		goto b8
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	iG = 1
	*(*uint8)(unsafe.Add(a, uint32(bS)+73)) = uint8(iG)
	al = 0
	goto s
b9:
	if bV == 0 {
		cm = bT
		goto U
	}
	iP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = bV
	bW = iP
	goto bS
X:
	goto b9
A:
	bV = 0
	goto X
B:
	if aV != 0 {
		bV = aV
		goto X
	}
	if bU == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn6684(m, bU)
	a = m.M
	b = m.StepsLeft
	goto A
b6:
	m.StepsLeft = b - 1
	iO = Fn1061(m, J)
	a = m.M
	b = m.StepsLeft
	aV = iO
	goto B
b8:
	m.StepsLeft = b - 1
	iN = Fn1064(m, bT, J)
	a = m.M
	b = m.StepsLeft
	aV = iN
	goto B
b7:
	m.StepsLeft = b - 1
	iM = Fn1063(m, J, 1)
	a = m.M
	b = m.StepsLeft
	aV = iM
	goto B
bU:
	iW = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(iW)
	goto bV
bX:
	b1 = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	iY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b1)+8))))
	if iY == 0 {
		goto k
	}
	iZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW+int32(uint32(D)>>6)&16380-192)))))
	if int32(uint32(iZ)>>(uint(int32(uint32(D)>>3))%32))&1 != 0 {
		b2 = D
		goto Y
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+16)))
	if i0 == 1 {
		goto ca
	}
cb:
	i5 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(D&-4096)+4)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, i5, D, i7)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, uint32(b0)))
	if ee == 0 {
		goto k
	}
	b2 = ee
Y:
	ef = *(*int32)(unsafe.Add(a, uint32(b2&-1048576)))
	if ef == 0 {
		goto k
	}
	af = ef
	goto bY
ca:
	i1 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+68))
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3+172)))
	if i2 != i4 {
		b2 = D
		goto Y
	}
	goto cb
bZ:
	*(*int32)(unsafe.Add(a, uint32(af)+156)) = 0
	goto k
b0:
	b4 = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	ja = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)+8))))
	if ja == 0 {
		goto l
	}
	jb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX+int32(uint32(ag)>>6)&16380-192)))))
	if int32(uint32(jb)>>(uint(int32(uint32(ag)>>3))%32))&1 != 0 {
		dG = bv
		goto Z
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+16)))
	if jc == 1 {
		goto cc
	}
cd:
	jh = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(ag&-4096)+4)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, jh, ag, jj)
	a = m.M
	b = m.StepsLeft
	hK = *(*int64)(unsafe.Add(a, uint32(b3)))
	if uint64(hK) < 18446743571198377984 {
		goto l
	}
	dG = hK
Z:
	eh = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dG)&-1048576)))
	if eh == 0 {
		goto l
	}
	ah = eh
	goto b1
cc:
	jd = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+68))
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf+172)))
	if je != jg {
		dG = bv
		goto Z
	}
	goto cd
b2:
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = 0
	goto l
b3:
	m.StepsLeft = b - 1
	Fn4953(m, ei)
	a = m.M
	b = m.StepsLeft
	goto b4
bA:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b5&1 == 0 {
		goto ce
	}
	b6 = 0
	b7 = b5 & -2
	jn = *(*int32)(unsafe.Add(a, uint32(b7)+112))
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo+172)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+112))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+968))
	if jr != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3511(m, jn+832)
	a = m.M
	b = m.StepsLeft
	switch b6 {
	case 0:
		goto cf
	case 1:
		goto cg
	case 2:
		goto ch
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	jm = 1
	*(*uint8)(unsafe.Add(a, uint32(b5)+73)) = uint8(jm)
	al = 0
	goto s
ci:
	if b8 == 0 {
		cm = b6
		goto U
	}
	jv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b9 = b8
	ca = jv
	goto bB
aa:
	goto ci
C:
	b8 = 0
	goto aa
D:
	if aY != 0 {
		b8 = aY
		goto aa
	}
	if b7 == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn6684(m, b7)
	a = m.M
	b = m.StepsLeft
	goto C
cf:
	m.StepsLeft = b - 1
	ju = Fn1061(m, J)
	a = m.M
	b = m.StepsLeft
	aY = ju
	goto D
ch:
	m.StepsLeft = b - 1
	jt = Fn1064(m, b6, J)
	a = m.M
	b = m.StepsLeft
	aY = jt
	goto D
cg:
	m.StepsLeft = b - 1
	js = Fn1063(m, J, 1)
	a = m.M
	b = m.StepsLeft
	aY = js
	goto D
bD:
	jD = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(jD)
	goto bE
bF:
	cl = cf
	goto R
bH:
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	jF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ch)+8))))
	if jF == 0 {
		goto i
	}
	jG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ+int32(uint32(F)>>6)&16380-192)))))
	if int32(uint32(jG)>>(uint(int32(uint32(F)>>3))%32))&1 != 0 {
		ci = F
		goto ab
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+16)))
	if jH == 1 {
		goto cj
	}
ck:
	jM = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(F&-4096)+4)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, jM, F, jO)
	a = m.M
	b = m.StepsLeft
	ep = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ep == 0 {
		goto i
	}
	ci = ep
ab:
	eq = *(*int32)(unsafe.Add(a, uint32(ci&-1048576)))
	if eq == 0 {
		goto i
	}
	ai = eq
	goto bI
cj:
	jI = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+68))
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK+172)))
	if jJ != jL {
		ci = F
		goto ab
	}
	goto ck
bJ:
	*(*int32)(unsafe.Add(a, uint32(ai)+156)) = 0
	goto i
bK:
	ck = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	jR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ck)+8))))
	if jR == 0 {
		goto j
	}
	jS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a0+int32(uint32(aj)>>6)&16380-192)))))
	if int32(uint32(jS)>>(uint(int32(uint32(aj)>>3))%32))&1 != 0 {
		dI = bw
		goto ac
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+16)))
	if jT == 1 {
		goto cl
	}
cm:
	jY = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj&-4096)+4)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, jY, aj, j0)
	a = m.M
	b = m.StepsLeft
	hL = *(*int64)(unsafe.Add(a, uint32(cj)))
	if uint64(hL) < 18446743571198377984 {
		goto j
	}
	dI = hL
ac:
	es = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dI)&-1048576)))
	if es == 0 {
		goto j
	}
	ak = es
	goto bL
cl:
	jU = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+68))
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW+172)))
	if jV != jX {
		dI = bw
		goto ac
	}
	goto cm
bM:
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = 0
	goto j
bN:
	m.StepsLeft = b - 1
	Fn4953(m, et)
	a = m.M
	b = m.StepsLeft
	goto bO
by:
	hz = 0
	hA = B
	goto J
bb:
	kc = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(kc)
	goto bc
be:
	h = a2
	goto Q
cn:
	eK = 16
	e = c + eK
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	km = m.G0
	a3 = km - eK
	m.G0 = a3
	m.StepsLeft = b - 1
	eL = Fn4935(m, q)
	a = m.M
	b = m.StepsLeft
	kn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if kn == 7 {
		goto co
	}
	m.StepsLeft = b - 1
	kF = Fn4937(m, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8613057
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.StepsLeft = b - 1
	kh = Fn4935(m, K)
	a = m.M
	b = m.StepsLeft
	eE = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if eE == 0 {
		goto cp
	}
	eI = eE
cq:
	m.StepsLeft = b - 1
	Fn4487(m, eC+-56, kh, eI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	m.StepsLeft = b - 1
	eF = Fn4935(m, K)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+44))
	cs = *(*int32)(unsafe.Add(a, uint32(eG)))
	if uint32(cr) < uint32(cs) {
		goto ad
	}
	ki = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	if uint32(cs+ki) < uint32(cr) {
		goto ad
	}
	m.StepsLeft = b - 1
	eH = Fn4922(m, eF, cr-cs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = eH
	eI = eH
	goto cq
x:
	m.G0 = eD - -64
	goto cn
bh:
	kk = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(R))) = kk
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(kl)
	oa = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = oa
	goto x
bg:
	n9 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(R))) = n9
	goto x
cr:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if kG != 0 {
		aG = cq
		goto n
	}
	kH = *(*int32)(unsafe.Add(a, uint32(e)+48))
	L = kH - 1
	if L == 0 {
		goto cs
	}
	eV = 0
	m.StepsLeft = b - 1
	eW = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if eW == eV {
		goto ct
	}
	an = eW
cu:
	*(*int64)(unsafe.Add(a, uint32(an)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(an))) = an + 16
	cz = an
cv:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if N != 0 {
		goto cw
	}
	f = cz
cx:
	if f == 0 {
		goto v
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(k6-e2) < uint32(L) {
		goto cy
	}
	g8 = e2
cz:
	mw = *(*int32)(unsafe.Add(a, uint32(f)))
	g9 = 3
	ha = mw + g8<<(uint(g9)%32)
	dh = ha
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(dh))) = -523986010112
	hb = dh + 8
	if uint32(hb) < uint32(ha+L<<(uint(g9)%32)) {
		dh = hb
		goto cA
	}
	mx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = mx + L
	hc = 0
	bk = hc
	di = hc
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = *(*int32)(unsafe.Add(a, uint32(h)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	if uint32(he) <= uint32(bk) {
		goto cC
	}
	my = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int64)(unsafe.Add(a, uint32(my+di))) = -506806140920
	hf = bk + 1
	if L != hf {
		bk = hf
		di = di + 8
		goto cB
	}
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(dj)
	mz = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = mz + dj
	bl = *(*int32)(unsafe.Add(a, uint32(d)+84))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1304)))
	*(*uint8)(unsafe.Add(a, uint32(bl)+1304)) = uint8(dj)
	ob = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = of
	hS = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = hS
	hh = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = hi
	mA = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = mA
	if base.I32_wrap_i64(hS) != 0 {
		goto cD
	}
	hj = hh
	hk = hi
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = h
	mF = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = mF
	og = *(*int64)(unsafe.Add(a, uint32(e)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+252)) = og
	if uint32(hk) < uint32(hj) {
		goto cF
	}
cG:
	*(*uint8)(unsafe.Add(a, uint32(bl)+1304)) = uint8(hg)
	mW = *(*int32)(unsafe.Add(a, uint32(d)+160))
	hu = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = mW - hu
	aG = hu
	goto n
co:
	ko = *(*int32)(unsafe.Add(a, uint32(q)+24))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+120))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+28))
	kr = *(*int32)(unsafe.Add(a, uint32(eL)+28))
	m.StepsLeft = b - 1
	eM = Fn4935(m, q)
	a = m.M
	b = m.StepsLeft
	ks = *(*int32)(unsafe.Add(a, uint32(eM)+36))
	kt = *(*int32)(unsafe.Add(a, uint32(eM)+32))
	m.StepsLeft = b - 1
	eN = Fn4935(m, q)
	a = m.M
	b = m.StepsLeft
	ku = *(*int32)(unsafe.Add(a, uint32(eN)+32))
	kv = *(*int32)(unsafe.Add(a, uint32(eN)+28))
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = eO
	ct = eL + kr
	*(*int32)(unsafe.Add(a, uint32(e))) = kq + ct
	a4 = ct + (ku - kv)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a4 + (ks - kt)
	if ct != 0 {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	eS = Fn4935(m, q)
	a = m.M
	b = m.StepsLeft
	kx = *(*int32)(unsafe.Add(a, uint32(eS)+36))
	m.StepsLeft = b - 1
	eT = Fn4935(m, q)
	a = m.M
	b = m.StepsLeft
	ky = *(*int32)(unsafe.Add(a, uint32(eT)+40))
	kz = *(*int32)(unsafe.Add(a, uint32(eT)+36))
	m.StepsLeft = b - 1
	Fn4699(m, c+56, e, eS+kx, ky-kz)
	a = m.M
	b = m.StepsLeft
	kA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if kA == 7 {
		goto cJ
	}
	eU = q
cK:
	kD = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = kD
	m.StepsLeft = b - 1
	kE = Fn4935(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = kE
	m.G0 = a3 + 16
	goto cr
cH:
	m.StepsLeft = b - 1
	Fn4977(m, 43, 8463534, 0)
	a = m.M
	b = m.StepsLeft
	kw = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = kw
	cv = eO
	hM = 0
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = 1
	eP = cu + cw
	*(*int32)(unsafe.Add(a, uint32(e))) = eP
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	dK = base.I64_extend_i32_u(int32(uint32(eQ)>>(uint(cw)%32)))<<(uint(base.I64_extend_i32_u(cv))%64) | hM
	if eQ&cw != 0 {
		cu = eP
		cv = cv + 7
		hM = dK
		goto cL
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = int64(uint64(dK) >> 6)
	eR = base.I32_wrap_i64(dK) & 63
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(eR)
	*(*int32)(unsafe.Add(a, uint32(a3))) = eR
	m.StepsLeft = b - 1
	Fn4977(m, 43, 8406582, a3)
	a = m.M
	b = m.StepsLeft
	goto cI
cJ:
	kB = *(*int32)(unsafe.Add(a, uint32(q)+24))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+120))
	eU = kC + 20
	goto cK
cs:
	kI = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(kI)
	aG = cq
	goto n
ct:
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	eX = 0
	cx = 24
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK+172)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+112))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+968))
	if kN != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn3511(m, kJ+832)
	a = m.M
	b = m.StepsLeft
	switch eX {
	case 0:
		goto cM
	case 1:
		goto cN
	case 2:
		goto cO
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	if cy == 0 {
		cz = eV
		goto cv
	}
	an = cy
	goto cu
ae:
	goto cP
E:
	cy = 0
	goto ae
F:
	if a5 != 0 {
		cy = a5
		goto ae
	}
	if d == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn6684(m, d)
	a = m.M
	b = m.StepsLeft
	goto E
cM:
	m.StepsLeft = b - 1
	kQ = Fn1061(m, cx)
	a = m.M
	b = m.StepsLeft
	a5 = kQ
	goto F
cO:
	m.StepsLeft = b - 1
	kP = Fn1064(m, eX, cx)
	a = m.M
	b = m.StepsLeft
	a5 = kP
	goto F
cN:
	m.StepsLeft = b - 1
	kO = Fn1063(m, cx, 1)
	a = m.M
	b = m.StepsLeft
	a5 = kO
	goto F
cw:
	kR = m.G0
	a6 = kR - 16
	m.G0 = a6
	if N != 0 {
		goto cQ
	}
cR:
	m.G0 = a6 + 16
	k5 = *(*int32)(unsafe.Add(a, uint32(h)))
	f = k5
	goto cx
cQ:
	cA = *(*int32)(unsafe.Add(a, uint32(N)))
	eY = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if eY != 0 {
		goto cS
	}
	cC = cA
cT:
	if N+16 != cC {
		goto cU
	}
cV:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto cR
cS:
	kS = m.G1
	S = cA
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int64)(unsafe.Add(a, uint32(S)))
	if uint64(bx) < 18446743571198377984 {
		goto m
	}
	ao = base.I32_wrap_i64(bx)
	a7 = ao & -1048576
	eZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if eZ == 0 {
		goto cX
	}
	ap = eZ
cY:
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = S
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+273)))
	if k2 != 1 {
		goto m
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	if k3 == S {
		goto cZ
	}
	m.StepsLeft = b - 1
	Fn1413(m, ap, a6+12)
	a = m.M
	b = m.StepsLeft
m:
	e1 = S + 8
	if uint32(e1) < uint32(cA+eY<<3) {
		S = e1
		goto cW
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(N)))
	cC = k4
	goto cT
cX:
	cB = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	kT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cB)+8))))
	if kT == 0 {
		goto m
	}
	kU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(ao)>>6)&16380-192)))))
	if int32(uint32(kU)>>(uint(int32(uint32(ao)>>3))%32))&1 != 0 {
		dL = bx
		goto af
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+16)))
	if kV == 1 {
		goto c0
	}
c1:
	kZ = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao&-4096)+4)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, kZ, ao, k1)
	a = m.M
	b = m.StepsLeft
	hN = *(*int64)(unsafe.Add(a, uint32(S)))
	if uint64(hN) < 18446743571198377984 {
		goto m
	}
	dL = hN
af:
	e0 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dL)&-1048576)))
	if e0 == 0 {
		goto m
	}
	ap = e0
	goto cY
c0:
	kW = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+68))
	kY = *(*int32)(unsafe.Add(a, uint32(kS+172)))
	if kX != kY {
		dL = bx
		goto af
	}
	goto c1
cZ:
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = 0
	goto m
cU:
	m.StepsLeft = b - 1
	Fn1062(m, cC)
	a = m.M
	b = m.StepsLeft
	goto cV
c2:
	m.StepsLeft = b - 1
	Fn6684(m, d)
	a = m.M
	b = m.StepsLeft
	goto v
cy:
	k7 = m.G0
	k = k7 - 16
	m.G0 = k
	if L != 1 {
		goto c3
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a8 == f+16 {
		H = a8
		aq = 2
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a9 == 0 {
		H = a8
		aq = 1
		goto G
	}
	if 134217727 < uint32(a9) {
		Z = 0
		goto q
	}
	cE = 1
	e7 = a9 << 4
	H = a8
	aq = a9<<(uint(cE)%32) | base.B2i32(7 < uint32(cE<<(uint(0-base.I32_clz(e7-cE))%32)-e7))
G:
	m.StepsLeft = b - 1
	ar = Fn1061(m, aq<<3)
	a = m.M
	b = m.StepsLeft
	if f+16 == H {
		goto c4
	}
	f8 = 0
	if ar == f8 {
		Z = f8
		goto q
	}
	lN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if lN == 0 {
		dg = H
		goto ag
	}
	aw = ar
	W = H
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W))) = -523986010112
	if 18446743571198377984 <= uint64(bz) {
		goto c6
	}
	*(*int64)(unsafe.Add(a, uint32(aw))) = bz
ah:
	gG = 8
	gH = W + gG
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	gI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gJ = c6 + gI<<3
	if uint32(gH) < uint32(gJ) {
		aw = aw + gG
		W = gH
		goto c5
	}
	if gI == 0 {
		goto c7
	}
	ma = m.G1
	X = c6
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(X)))
	if uint64(hQ) < 18446743571198377984 {
		goto a
	}
	ay = base.I32_wrap_i64(hQ)
	Y = ay & -1048576
	gK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if gK == 0 {
		goto c9
	}
	p = gK
da:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = X
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if mk != 1 {
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if ml == X {
		goto db
	}
	mm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if mm == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gM = -2
	c9 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	gN = c9 * -480352335
	if uint32(gN) <= 1 {
		goto dc
	}
	bi = gN & gM
dd:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	gP = int32(uint32(bi) >> (uint(gO) % 32))
	gQ = gP << 2
	gR = az + gQ
	da = *(*int32)(unsafe.Add(a, uint32(gR)))
	if da == 0 {
		goto a
	}
	gS = 32 - gO
	if az != 0 {
		goto de
	}
	gT = 0
df:
	gU = az + gT<<2
	if bi == da&-2 {
		goto dg
	}
dh:
	gV = -1
	gW = int32(int64(gV<<(uint(gS)%32)) ^ int64(gV))
	gX = gW & (gP + 1)
	gY = az + gX<<2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	if gZ == 0 {
		goto a
	}
	db = 2
	dc = gZ
	dd = gX
	g0 = gY
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == dc&-2 {
		goto dj
	}
dk:
	g1 = (db + dd) & gW
	g2 = az + g1<<2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if g3 != 0 {
		db = db + 1
		dc = g3
		dd = g1
		g0 = g2
		goto di
	}
a:
	g7 = X + 8
	if uint32(g7) < uint32(gJ) {
		X = g7
		goto c8
	}
	mu = *(*int32)(unsafe.Add(a, uint32(f)))
	dg = mu
ag:
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
H:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	Z = 1
q:
	m.G0 = k + 16
	if Z == 0 {
		goto c2
	}
	mv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g8 = mv
	goto cz
c3:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = L + e3
	if base.B2i32(uint32(cD) < uint32(e3))|base.B2i32(134217727 < uint32(cD)) != 0 {
		Z = 0
		goto q
	}
	e4 = 0
	e5 = 3
	e6 = (e4 - base.I32_clz(cD<<(uint(e5)%32)-1)) & 31
	if uint32(e6) < uint32(e5) {
		Z = e4
		goto q
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(f)))
	H = k8
	aq = int32(uint32(int32(1)<<(uint(e6)%32)) >> 3)
	goto G
c4:
	e8 = 0
	if ar == e8 {
		Z = e8
		goto q
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e9 == 0 {
		goto H
	}
	as = ar
	T = H
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(T))) = -523986010112
	if 18446743571198377984 <= uint64(by) {
		goto dm
	}
	*(*int64)(unsafe.Add(a, uint32(as))) = by
ai:
	fG = 8
	fH = T + fG
	if uint32(fH) < uint32(H+e9<<3) {
		as = as + fG
		T = fH
		goto dl
	}
	fI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fI == 0 {
		goto H
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(f)))
	lt = m.G1
	U = fJ
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = *(*int64)(unsafe.Add(a, uint32(U)))
	if uint64(hO) < 18446743571198377984 {
		goto b
	}
	au = base.I32_wrap_i64(hO)
	V = au & -1048576
	fK = *(*int32)(unsafe.Add(a, uint32(V)))
	if fK == 0 {
		goto do
	}
	n = fK
dp:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = U
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if lD != 1 {
		goto b
	}
	lE = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if lE == U {
		goto dq
	}
	lF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if lF == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fM = -2
	cQ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	fN = cQ * -480352335
	if uint32(fN) <= 1 {
		goto dr
	}
	bd = fN & fM
ds:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	fP = int32(uint32(bd) >> (uint(fO) % 32))
	fQ = fP << 2
	fR = av + fQ
	cR = *(*int32)(unsafe.Add(a, uint32(fR)))
	if cR == 0 {
		goto b
	}
	fS = 32 - fO
	if av != 0 {
		goto dt
	}
	fT = 0
du:
	fU = av + fT<<2
	if bd == cR&-2 {
		goto dv
	}
dw:
	fV = -1
	fW = int32(int64(fV<<(uint(fS)%32)) ^ int64(fV))
	fX = fW & (fP + 1)
	fY = av + fX<<2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if fZ == 0 {
		goto b
	}
	cS = 2
	cT = fZ
	cU = fX
	f0 = fY
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd == cT&-2 {
		goto dy
	}
dz:
	f1 = (cS + cU) & fW
	f2 = av + f1<<2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if f3 != 0 {
		cS = cS + 1
		cT = f3
		cU = f1
		f0 = f2
		goto dx
	}
b:
	f7 = U + 8
	if uint32(f7) < uint32(fJ+fI<<3) {
		U = f7
		goto dn
	}
	goto H
dm:
	fa = base.I32_wrap_i64(by) & -1048576
	l = *(*int32)(unsafe.Add(a, uint32(fa)))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if k9 != 1 {
		goto c
	}
	la = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if la == T {
		goto dA
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if lb == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fb = -2
	cF = *(*int32)(unsafe.Add(a, uint32(k+12)))
	fc = cF * -480352335
	if uint32(fc) <= 1 {
		goto dB
	}
	ba = fc & fb
dC:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	fe = int32(uint32(ba) >> (uint(fd) % 32))
	ff = fe << 2
	fg = at + ff
	cG = *(*int32)(unsafe.Add(a, uint32(fg)))
	if cG == 0 {
		goto c
	}
	fh = 32 - fd
	if at != 0 {
		goto dD
	}
	fi = 0
dE:
	fj = at + fi<<2
	if ba == cG&-2 {
		goto dF
	}
dG:
	fk = -1
	fl = int32(int64(fk<<(uint(fh)%32)) ^ int64(fk))
	fm = fl & (fe + 1)
	fn = at + fm<<2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	if fo == 0 {
		goto c
	}
	cH = 2
	cI = fo
	cJ = fm
	fp = fn
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba == cI&-2 {
		goto dI
	}
dJ:
	fq = (cH + cJ) & fl
	fr = at + fq<<2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	if fs != 0 {
		cH = cH + 1
		cI = fs
		cJ = fq
		fp = fr
		goto dH
	}
c:
	*(*int64)(unsafe.Add(a, uint32(as))) = by
	r = *(*int32)(unsafe.Add(a, uint32(fa)))
	if r == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = as
	fw = k + 12
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if lj != 1 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+256))
	fy = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if fy != 0 {
		goto dK
	}
dL:
	fC = *(*int32)(unsafe.Add(a, uint32(bc)+84))
	if fC != 0 {
		goto dM
	}
dN:
	lo = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if lo != 0 {
		goto dO
	}
dP:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	lq = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if uint32(lr) < uint32(ls) {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3388(m, r, 19)
	a = m.M
	b = m.StepsLeft
t:
	goto ai
dA:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	goto c
dB:
	ba = fb
	goto dC
dD:
	fi = int32(1) << (uint(fh) % 32)
	goto dE
aj:
	if uint32(cK) < 2 {
		goto c
	}
	if cK&1 != 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
dR:
	lf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fu = 1
	fv = lf - fu
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fv
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	lh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lh != 0 {
		goto dS
	}
	bb = 0
dT:
	if base.B2i32(uint32(bb) < 5)|base.B2i32(uint32(int32(uint32(bb)>>2)) < uint32(fv)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	li = Fn1135(m, l, int32(uint32(bb)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
dF:
	lc = *(*int32)(unsafe.Add(a, uint32(ff+fj)))
	if lc == cF {
		cK = cG
		cL = fg
		goto aj
	}
	goto dG
dI:
	ld = *(*int32)(unsafe.Add(a, uint32(fj+cJ<<2)))
	if ld == cF {
		cK = cI
		cL = fp
		goto aj
	}
	goto dJ
dQ:
	ft = 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ft
	le = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = le + ft
	goto dR
dS:
	bb = fu << (uint(32-lg) % 32)
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	lk = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	cM = lk
	fz = fy << 2
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cM)))
	if uint32(fx-ll) <= 1048575 {
		goto t
	}
	fA = 4
	fB = fz - fA
	if fB != 0 {
		cM = cM + fA
		fz = fB
		goto dV
	}
	goto dL
dM:
	lm = *(*int32)(unsafe.Add(a, uint32(bc)+80))
	cN = lm
	fD = fC << 2
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = *(*int32)(unsafe.Add(a, uint32(cN)))
	if uint32(fx-ln) <= 1048575 {
		goto t
	}
	fE = 4
	fF = fD - fE
	if fF != 0 {
		cN = cN + fE
		fD = fF
		goto dW
	}
	goto dN
dO:
	m.StepsLeft = b - 1
	lp = Fn1535(m, r, r+28)
	a = m.M
	b = m.StepsLeft
	if lp == 0 {
		goto dU
	}
	goto dP
do:
	cO = *(*int32)(unsafe.Add(a, uint32(V)+32))
	lu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cO)+8))))
	if lu == 0 {
		goto b
	}
	lv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(au)>>6)&16380-192)))))
	if int32(uint32(lv)>>(uint(int32(uint32(au)>>3))%32))&1 != 0 {
		cP = V
		goto ak
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+16)))
	if lw == 1 {
		goto dX
	}
dY:
	lA = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(au&-4096)+4)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, lA, au, lC)
	a = m.M
	b = m.StepsLeft
	hP = *(*int64)(unsafe.Add(a, uint32(U)))
	if uint64(hP) < 18446743571198377984 {
		goto b
	}
	cP = base.I32_wrap_i64(hP) & -1048576
ak:
	fL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if fL == 0 {
		goto b
	}
	n = fL
	goto dp
dX:
	lx = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+68))
	lz = *(*int32)(unsafe.Add(a, uint32(lt+172)))
	if ly != lz {
		cP = V
		goto ak
	}
	goto dY
dq:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 0
	goto b
dr:
	bd = fM
	goto ds
dt:
	fT = int32(1) << (uint(fS) % 32)
	goto du
al:
	if uint32(cV) < 2 {
		goto b
	}
	if cV&1 != 0 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
d0:
	lJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	f5 = 1
	f6 = lJ - f5
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f6
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	lL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if lL != 0 {
		goto d1
	}
	be = 0
d2:
	if base.B2i32(uint32(be) < 5)|base.B2i32(uint32(int32(uint32(be)>>2)) < uint32(f6)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	lM = Fn1135(m, n, int32(uint32(be)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
dv:
	lG = *(*int32)(unsafe.Add(a, uint32(fQ+fU)))
	if lG == cQ {
		cV = cR
		cW = fR
		goto al
	}
	goto dw
dy:
	lH = *(*int32)(unsafe.Add(a, uint32(fU+cU<<2)))
	if lH == cQ {
		cV = cT
		cW = f0
		goto al
	}
	goto dz
dZ:
	f4 = 1
	*(*int32)(unsafe.Add(a, uint32(cW))) = f4
	lI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = lI + f4
	goto d0
d1:
	be = f5 << (uint(32-lK) % 32)
	goto d2
c6:
	f9 = base.I32_wrap_i64(bz) & -1048576
	o = *(*int32)(unsafe.Add(a, uint32(f9)))
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = W
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if lO != 1 {
		goto d
	}
	lP = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if lP == W {
		goto d3
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if lQ == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ga = -2
	cX = *(*int32)(unsafe.Add(a, uint32(k+12)))
	gb = cX * -480352335
	if uint32(gb) <= 1 {
		goto d4
	}
	bf = gb & ga
d5:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	gd = int32(uint32(bf) >> (uint(gc) % 32))
	ge = gd << 2
	gf = ax + ge
	cY = *(*int32)(unsafe.Add(a, uint32(gf)))
	if cY == 0 {
		goto d
	}
	gg = 32 - gc
	if ax != 0 {
		goto d6
	}
	gh = 0
d7:
	gi = ax + gh<<2
	if bf == cY&-2 {
		goto d8
	}
d9:
	gj = -1
	gk = int32(int64(gj<<(uint(gg)%32)) ^ int64(gj))
	gl = gk & (gd + 1)
	gm = ax + gl<<2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	if gn == 0 {
		goto d
	}
	cZ = 2
	c0 = gn
	c1 = gl
	gp = gm
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == c0&-2 {
		goto eb
	}
ec:
	gq = (cZ + c1) & gk
	gr = ax + gq<<2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	if gs != 0 {
		cZ = cZ + 1
		c0 = gs
		c1 = gq
		gp = gr
		goto ea
	}
d:
	*(*int64)(unsafe.Add(a, uint32(aw))) = bz
	s = *(*int32)(unsafe.Add(a, uint32(f9)))
	if s == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aw
	gw = k + 12
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if lY != 1 {
		goto u
	}
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+256))
	gy = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if gy != 0 {
		goto ed
	}
ee:
	gC = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	if gC != 0 {
		goto ef
	}
eg:
	l5 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if l5 != 0 {
		goto eh
	}
ei:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	l7 = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	l9 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(l8) < uint32(l9) {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3388(m, s, 19)
	a = m.M
	b = m.StepsLeft
u:
	goto ah
d3:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	goto d
d4:
	bf = ga
	goto d5
d6:
	gh = int32(1) << (uint(gg) % 32)
	goto d7
am:
	if uint32(c2) < 2 {
		goto d
	}
	if c2&1 != 0 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
ek:
	lU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gu = 1
	gv = lU - gu
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = gv
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	lW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if lW != 0 {
		goto el
	}
	bg = 0
em:
	if base.B2i32(uint32(bg) < 5)|base.B2i32(uint32(int32(uint32(bg)>>2)) < uint32(gv)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	lX = Fn1135(m, o, int32(uint32(bg)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
d8:
	lR = *(*int32)(unsafe.Add(a, uint32(ge+gi)))
	if lR == cX {
		c2 = cY
		c3 = gf
		goto am
	}
	goto d9
eb:
	lS = *(*int32)(unsafe.Add(a, uint32(gi+c1<<2)))
	if lS == cX {
		c2 = c0
		c3 = gp
		goto am
	}
	goto ec
ej:
	gt = 1
	*(*int32)(unsafe.Add(a, uint32(c3))) = gt
	lT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = lT + gt
	goto ek
el:
	bg = gu << (uint(32-lV) % 32)
	goto em
en:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	lZ = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	c4 = lZ
	gz = gy << 2
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if uint32(gx-l2) <= 1048575 {
		goto u
	}
	gA = 4
	gB = gz - gA
	if gB != 0 {
		c4 = c4 + gA
		gz = gB
		goto eo
	}
	goto ee
ef:
	l3 = *(*int32)(unsafe.Add(a, uint32(bh)+80))
	c5 = l3
	gD = gC << 2
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if uint32(gx-l4) <= 1048575 {
		goto u
	}
	gE = 4
	gF = gD - gE
	if gF != 0 {
		c5 = c5 + gE
		gD = gF
		goto ep
	}
	goto eg
eh:
	m.StepsLeft = b - 1
	l6 = Fn1535(m, s, s+28)
	a = m.M
	b = m.StepsLeft
	if l6 == 0 {
		goto en
	}
	goto ei
c7:
	dg = c6
	goto ag
c9:
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	mb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)+8))))
	if mb == 0 {
		goto a
	}
	mc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y+int32(uint32(ay)>>6)&16380-192)))))
	if int32(uint32(mc)>>(uint(int32(uint32(ay)>>3))%32))&1 != 0 {
		c8 = Y
		goto an
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+16)))
	if md == 1 {
		goto eq
	}
er:
	mh = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(ay&-4096)+4)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, mh, ay, mj)
	a = m.M
	b = m.StepsLeft
	hR = *(*int64)(unsafe.Add(a, uint32(X)))
	if uint64(hR) < 18446743571198377984 {
		goto a
	}
	c8 = base.I32_wrap_i64(hR) & -1048576
an:
	gL = *(*int32)(unsafe.Add(a, uint32(c8)))
	if gL == 0 {
		goto a
	}
	p = gL
	goto da
eq:
	me = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(me)+68))
	mg = *(*int32)(unsafe.Add(a, uint32(ma+172)))
	if mf != mg {
		c8 = Y
		goto an
	}
	goto er
db:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 0
	goto a
dc:
	bi = gM
	goto dd
de:
	gT = int32(1) << (uint(gS) % 32)
	goto df
ao:
	if uint32(de) < 2 {
		goto a
	}
	if de&1 != 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
et:
	mq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	g5 = 1
	g6 = mq - g5
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g6
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ms = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ms != 0 {
		goto eu
	}
	bj = 0
ev:
	if base.B2i32(uint32(bj) < 5)|base.B2i32(uint32(int32(uint32(bj)>>2)) < uint32(g6)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mt = Fn1135(m, p, int32(uint32(bj)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
dg:
	mn = *(*int32)(unsafe.Add(a, uint32(gQ+gU)))
	if mn == c9 {
		de = da
		df = gR
		goto ao
	}
	goto dh
dj:
	mo = *(*int32)(unsafe.Add(a, uint32(gU+dd<<2)))
	if mo == c9 {
		de = dc
		df = g0
		goto ao
	}
	goto dk
es:
	g4 = 1
	*(*int32)(unsafe.Add(a, uint32(df))) = g4
	mp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = mp + g4
	goto et
eu:
	bj = g5 << (uint(32-mr) % 32)
	goto ev
cC:
	mX = m.G0
	bm = mX - 16
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = he
	*(*int32)(unsafe.Add(a, uint32(bm))) = bk
	m.StepsLeft = b - 1
	mY = Fn10873(m, 8584077, bm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = mY
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	mB = *(*int32)(unsafe.Add(a, uint32(e)+56))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+4))
	m.StepsLeft = b - 1
	m.T0[mC].(func(*base.Module, int32, int32))(m, c+72, c+232)
	a = m.M
	b = m.StepsLeft
	mD = *(*int32)(unsafe.Add(a, uint32(c)+228))
	mE = *(*int32)(unsafe.Add(a, uint32(c)+224))
	hj = mE
	hk = mD
	goto cE
ew:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8616483
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	dk = c + 232
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+232))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	m.StepsLeft = b - 1
	mI = m.T0[mH].(func(*base.Module, int32) int32)(m, dk)
	a = m.M
	b = m.StepsLeft
	if mI == 0 {
		goto ey
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c)+232))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+12))
	m.StepsLeft = b - 1
	mN = m.T0[mM].(func(*base.Module, int32, int32, int32) int32)(m, dk, d, c+176)
	a = m.M
	b = m.StepsLeft
	if mN != 0 {
		goto ez
	}
	*(*uint8)(unsafe.Add(a, uint32(bl)+1304)) = uint8(hg)
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = mQ - 1
	goto v
ap:
	mR = *(*int32)(unsafe.Add(a, uint32(c)+228))
	mS = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(mS) <= uint32(mR) {
		goto ew
	}
	m.StepsLeft = b - 1
	mT = Fn4375(m, c+216, dk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = mT
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	mU = *(*int32)(unsafe.Add(a, uint32(c)+228))
	ht = mU + 1
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = ht
	mV = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(ht) < uint32(mV) {
		goto ex
	}
	goto cG
eA:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8616522
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+200))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if aA != 0 {
		goto eC
	}
	hs = dl
eD:
	if hs != aA {
		goto eA
	}
	goto ap
eC:
	hl = 0
	hm = aA - dl
	if uint32(hm) <= uint32(aA) {
		goto eE
	}
	hn = hl
eF:
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ho = mJ
	dm = hl
	hp = dl
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dm == hn {
		goto eB
	}
	dn = hp + 1
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = dn
	do = ho
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = 1
	dp = do + hq
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = dp
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if mK&hq != 0 {
		do = dp
		goto eH
	}
	hr = dm + 1
	if hr != aA {
		ho = dp
		dm = hr
		hp = dn
		goto eG
	}
	hs = dn
	goto eD
eE:
	hn = hm
	goto eF
ez:
	mO = *(*int32)(unsafe.Add(a, uint32(c)+200))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if mO == mP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8616522
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	dr = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = dr + 3936
	hx = *(*int32)(unsafe.Add(a, uint32(dr)+3940))
	*(*int32)(unsafe.Add(a, uint32(d)+1108)) = hx
	*(*int32)(unsafe.Add(a, uint32(hx))) = dq
	*(*int32)(unsafe.Add(a, uint32(dr)+3940)) = dq
	goto aP
aQ:
	m7 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+68))
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9+172)))
	if m8 != na {
		goto o
	}
	goto aR
K:
	if uint64(ad) < 18446743571198377984 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ad)&-1048576)))
	if aD == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aB
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+273)))
	if nf != 1 {
		goto g
	}
	ng = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	if aB == ng {
		goto eI
	}
	m.StepsLeft = b - 1
	Fn1413(m, aD, aa+12)
	a = m.M
	b = m.StepsLeft
	goto g
aS:
	ne = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ad)&-1048576)))
	if ne != 0 {
		goto g
	}
	goto aT
eI:
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = 0
	goto g
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = dv + 3816
	hy = *(*int32)(unsafe.Add(a, uint32(dv)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = hy
	*(*int32)(unsafe.Add(a, uint32(hy))) = du
	*(*int32)(unsafe.Add(a, uint32(dv)+3820)) = du
	goto aV
aW:
	no = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	np = *(*int32)(unsafe.Add(a, uint32(no)+68))
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq+172)))
	if np != nr {
		goto p
	}
	goto aX
L:
	if w == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if aF == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aE
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+273)))
	if nw != 1 {
		goto h
	}
	nx = *(*int32)(unsafe.Add(a, uint32(aF)+156))
	if aE == nx {
		goto eJ
	}
	m.StepsLeft = b - 1
	Fn1413(m, aF+128, ab+12)
	a = m.M
	b = m.StepsLeft
	goto h
aY:
	nv = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if nv != 0 {
		goto h
	}
	goto aZ
eJ:
	*(*int32)(unsafe.Add(a, uint32(aF)+156)) = 0
	goto h
aC:
	dA = *(*int32)(unsafe.Add(a, uint32(bq)+32))
	nA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dA)+8))))
	if nA == 0 {
		goto e
	}
	nB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(nB)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		dB = I
		goto aq
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+16)))
	if nC == 1 {
		goto eK
	}
eL:
	nH = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, nH, I, nJ)
	a = m.M
	b = m.StepsLeft
	hC = *(*int32)(unsafe.Add(a, uint32(dz)))
	if hC == 0 {
		goto e
	}
	dB = hC
aq:
	hD = *(*int32)(unsafe.Add(a, uint32(dB&-1048576)))
	if hD == 0 {
		goto e
	}
	aH = hD
	goto aD
eK:
	nD = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+68))
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF+172)))
	if nE != nG {
		dB = I
		goto aq
	}
	goto eL
aE:
	*(*int32)(unsafe.Add(a, uint32(aH)+156)) = 0
	goto e
aF:
	dD = *(*int32)(unsafe.Add(a, uint32(br)+32))
	nM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dD)+8))))
	if nM == 0 {
		goto f
	}
	nN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(br+int32(uint32(aI)>>6)&16380-192)))))
	if int32(uint32(nN)>>(uint(int32(uint32(aI)>>3))%32))&1 != 0 {
		dN = bA
		goto ar
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+16)))
	if nO == 1 {
		goto eM
	}
eN:
	nT = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(aI&-4096)+4)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, nT, aI, nV)
	a = m.M
	b = m.StepsLeft
	hT = *(*int64)(unsafe.Add(a, uint32(dC)))
	if uint64(hT) < 18446743571198377984 {
		goto f
	}
	dN = hT
ar:
	hF = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dN)&-1048576)))
	if hF == 0 {
		goto f
	}
	aJ = hF
	goto aG
eM:
	nP = *(*int32)(unsafe.Add(a, uint32(br)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+68))
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR+172)))
	if nQ != nS {
		dN = bA
		goto ar
	}
	goto eN
aH:
	*(*int32)(unsafe.Add(a, uint32(aJ)+28)) = 0
	goto f
aI:
	m.StepsLeft = b - 1
	Fn4953(m, hG)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	nY = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	hH = nY
	goto aL
aM:
	nZ = *(*int32)(unsafe.Add(a, uint32(dE)+792))
	*(*int32)(unsafe.Add(a, uint32(dE)+792)) = nZ - 1
	goto aN
}
func Fn5400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var eD, b, eE, eF, bL, bM, ak, al, aL, eG, eH, eI, bN, eJ, eK, eL int32
	var eM, R, eN, bO, bP, aM, eO, eP, eQ, eR, eS, aN, eT, eU, bQ, eV int32
	var eW, bR, eX, bS, eY, bT, bU, eZ, e0, bV, bW, e1, S, e2, u, aO int32
	var bX, bY, e3, s, bZ, B, C, b0, b1, b2, e4, e5, b3, aP, e6, e7 int32
	var e8, b4, b5, b6, b7, e9, b8, fa, fb, fc, am, fd, fe, ff, b9, ca int32
	var an, cb, fg, aQ, fh, aR, fi, n, fj, fk, cc, fl, fm, cd, ce, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, ao, fy, fz, fA, fB, aS int32
	var fC, I, T, fD, fE, cf, fF, fG, fH, cg, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, U, ch, fQ, fR, fS, fT, fU, fV, D, fW, V, ci, fX, ap int32
	var fY, fZ, f0, f1, f2, f3, f4, cj, f5, f6, f7, ck, cl, f8, W, aq int32
	var cm, g, cn, f9, ga, gb, aT, co, cp, gc, gd, ge, gf, gg, gh, cq int32
	var gi, gj, v, cr, gk, gl, gm, gn, gp, aU, cs, gq, gr, gs, aV, gt int32
	var gu, ar, h, ct, X, gv, gw, cu, aW, cv, aX, cw, cx, gx, gy, gz int32
	var gA, gB, gC, cy, gD, gE, w, cz, gF, gG, gH, gI, gJ, aY, cA, gK int32
	var gL, gM, aZ, gN, gO, cB, cC, as, Y, at, cD, e, Z, cE, N, gP int32
	var gQ, cF, a0, a1, cG, cH, gR, gS, gT, gU, gV, gW, cI, gX, gY, x int32
	var cJ, gZ, g0, g1, g2, g3, a2, cK, g4, g5, g6, a3, g7, g8, cL, a4 int32
	var a5, au, i, cM, aa, g9, ha, cN, a6, cO, a7, cP, cQ, hb, hc, hd int32
	var he, hf, hg, cR, hh, hi, y, cS, hj, hk, hl, hm, hn, a8, cT, ho int32
	var hp, hq, a9, hr, hs, av, cU, ht, ba, hu, k, bb, hv, hw, hx, aw int32
	var hy, hz, cV, hA, hB, cW, bc, cX, hC, hD, cY, hE, hF, cZ, hG, bd int32
	var hH, hI, hJ, hK, be, bf, bg, bh, hL, c0, hM, c1, hN, hO, hP, hQ int32
	var bi, hR, hS, hT, c2, c3, hU, hV, hW, hX, hY, hZ, bj, h0, h1, h2 int32
	var h3, c4, h4, c5, c6, c7, h5, h6, h7, h8, c8, c9, h9, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, ab, bk, l, da int32
	var ac, iq, ir, db, bl, dc, bm, dd, de, is, it, iu, iv, iw, z, df int32
	var ix, bn, bo, dg, ax, dh, ad, iy, d, bp, di, iz, iA, iB, iC, dj int32
	var dk, iD, dl, ay, iE, iF, iG, iH, dm, dn, do, iI, iJ, iK, dp, iL int32
	var E, iM, dq, dr, ds, ae, dt, af, az, iN, bq, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, j, du, O, dv, iY, iZ, dw, br, bs, bt, dx int32
	var i0, i1, i2, i3, i4, dy, i5, i6, i7, bu, i8, i9, ja, dz, dA, dB int32
	var jb, jc, jd, je, dC, dD, dE, jf, jg, jh, ji, dF, dG, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, t, aA, jy, dH int32
	var jz, ag, dI, dJ, aB, dK, aC, bv, dL, dM, bw, jA, dN, dO, dP, dQ int32
	var bx, by, aD, jB, dR, dS, dT, dU, jC, aE, bz, dV, q, jD, dW, P int32
	var jE, jF, jG, jH, dX, jI, dY, jJ, jK, jL, jM, jN, jO, dZ, d0, d1 int32
	var d2, Q, jP, jQ, jR, jS, jT, jU, aF, jV, jW, d3, A, f, bA, jX int32
	var d4, jY, jZ, d5, ah, j0, j1, d6, j2, d7, j3, j4, j5, d8, aG, J int32
	var r, j6, j7, j8, d9, bB, aH, ea, eb, ec, bC, bD, j9, ed, ka, kb int32
	var kc, ee, ef, kd, ke, F, eg, aI, kf, kg, kh, ki, eh, ei, ej, kj int32
	var kk, kl, ek, km, ai, el, em, G, kn, en, eo, ep, K, ko, kp, kq int32
	var kr, o, ks, kt, ku, kv, kw, H, bE, kx int32
	var bF, bG, aJ, eq, er, ky, kz, kA, aj, es, et, eu, ev, aK, ew, ex int64
	var bH, kB, ey, kC, kD, kE, bI int64
	var L, ez, bJ, eA, eB, eC, p, bK float64
	_, _, _, _, _, _, _, _, _ = gj, gt, gE, gN, gY, g7, hi, hr, jD
	eD = m.G0
	b = eD - 192
	m.G0 = b
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25412120
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = 12
	bM = b + bL
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bM
	ak = l0 + bL
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	al = b + 20
	aL = *(*int32)(unsafe.Add(a, _consts[52]))
	if aL != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 12
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	aN = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	if aN != 1 {
		goto ai
	}
	m.StepsLeft = c - 1
	eT = Fn5002(m, l0, l1, b+188)
	a = m.M
	c = m.StepsLeft
	if eT == 0 {
		goto t
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bQ = eU
aj:
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	bR = *(*int32)(unsafe.Add(a, uint32(eW+56)))
	eX = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	if bQ != eX {
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+912))
	if bS == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 20
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	bT = 0
	m.StepsLeft = c - 1
	bU = Fn1633(m, l0, 17, bT, b+72, bT)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e0
	if bU != 0 {
		goto u
	}
t:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f2
	o = 0
a:
	ks = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ks))) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kv
	m.G0 = b + 192
	m.StepsLeft = c
	return o
q:
	kw = m.G0
	H = kw - 1056
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 8579281
	bE = H + 32
	m.StepsLeft = c - 1
	Fn3720(m, bE, 8452071, H+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	kx = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = c - 1
	Fn973(m, kx, 8631474, H)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = bE
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int64)(unsafe.Add(a, uint32(fW+24))) = base.I64_extend_i32_u(D<<1|W) | -541165879296
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aq+16))) = base.I64_extend_i32_u(cm) | -498216206336
	g = *(*int32)(unsafe.Add(a, uint32(cm&-1048576)))
	if g == 0 {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if cn != aq {
		goto ak
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+192))
	switch f9 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
ak:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if gc != 1 {
		goto d
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aq&-1048576)))
	if gd != 0 {
		goto d
	}
	if cn != 0 {
		goto an
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = aq
	gf = *(*int32)(unsafe.Add(a, uint32(g)+172))
	gg = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(gf) < uint32(gg) {
		goto d
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+272)))
	if gh == 0 {
		goto ap
	}
aq:
	v = *(*int32)(unsafe.Add(a, uint32(g)+256))
	cr = *(*int32)(unsafe.Add(a, uint32(v)+144))
	gk = *(*int32)(unsafe.Add(a, uint32(cr)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+968))
	if gl == 3 {
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(v)+204))
	if gm != 99 {
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v)+208)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aU = gp - 1
	cs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(cs) <= uint32(aU) {
		goto ar
	}
	gq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(gq+aU<<2)))
	*(*int32)(unsafe.Add(a, uint32(v)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(v))) = gr - -1048576
	gs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aV = *(*int32)(unsafe.Add(a, uint32(gs)+68))
	gt = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aV)+1260)), base.Ui32(int32(1))))
	gu = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aV)+1276)), uint32(gu))
	m.StepsLeft = c - 1
	Fn7353(m, aV)
	a = m.M
	c = m.StepsLeft
d:
	if l3 == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(ar+32))) = bF
	if uint64(bF) < 18446743571198377984 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bF)&-1048576)))
	if h == 0 {
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if ct != ar {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if 3 <= uint32(X) {
		goto as
	}
	gw = *(*int32)(unsafe.Add(a, uint32(h)+196))
	cu = gw + X
	if uint32(cu) < 2 {
		goto v
	}
	aW = cu
at:
	cv = 2
	if uint32(cv) <= uint32(X) {
		goto au
	}
	aX = X
av:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aX
	cw = 3
	if uint32(aW) <= uint32(cw) {
		goto aw
	}
	cx = aW
ax:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = cx - aX
f:
	if uint32(D) <= 3 {
		goto ay
	}
	a4 = 0
	m.StepsLeft = c - 1
	a5 = Fn1191(m, l0, D, l2+8, a4)
	a = m.M
	c = m.StepsLeft
	if a5 == a4 {
		o = a4
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(au+40))) = base.I64_extend_i32_u(a5) | -498216206336
	i = *(*int32)(unsafe.Add(a, uint32(a5&-1048576)))
	if i == 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if cM != au {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if 4 <= uint32(aa) {
		goto az
	}
	ha = *(*int32)(unsafe.Add(a, uint32(i)+196))
	cN = ha + aa
	if uint32(cN) < 3 {
		goto w
	}
	a6 = cN
aA:
	cO = 3
	if uint32(cO) <= uint32(aa) {
		goto aB
	}
	a7 = aa
aC:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = a7
	cP = 4
	if uint32(a6) <= uint32(cP) {
		goto aD
	}
	cQ = a6
aE:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = cQ - a7
b:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(av)))
	ht = *(*int32)(unsafe.Add(a, uint32(cU)))
	ba = *(*int32)(unsafe.Add(a, uint32(ht)))
	if base.B2i32(ba != 25515568)&base.B2i32(ba != 25515592) != 0 {
		goto G
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(av+16)))
	if aJ&16384 != 0 {
		goto G
	}
	if aJ&96 == 0 {
		goto aF
	}
	if base.B2i32(aJ&64 == 0) == 0 {
		goto aG
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(av+32)))
	hN = *(*int32)(unsafe.Add(a, uint32(c1)+52))
	if hN != 0 {
		bi = c1
		goto H
	}
	m.StepsLeft = c - 1
	hO = Fn6760(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if hO != 0 {
		goto I
	}
	o = 0
	goto a
aH:
	if ap == 25455664 {
		goto aI
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+4)))
	if f4&48 == 0 {
		goto aJ
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if cl == ck {
		W = ck
		goto k
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cl)+32))
	W = base.B2i32(f8 != 0)
	goto k
aK:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ch
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f0
	goto t
x:
	D = l3 - base.B2i32(l3 != 0)
	fW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	fX = *(*int32)(unsafe.Add(a, uint32(ci)))
	ap = *(*int32)(unsafe.Add(a, uint32(fX)))
	if base.B2i32(ap != 25515568)&base.B2i32(ap != 25515592) != 0 {
		goto aH
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(V+17))))
	W = fY & 1
	goto k
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	eG = *(*int32)(unsafe.Add(a, uint32(l1)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bN = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	if bN == eL {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	eM = m.G0
	R = eM - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = -1
	m.StepsLeft = c - 1
	eN = Fn6863(m, l0, al, b+72, R+12)
	a = m.M
	c = m.StepsLeft
	if eN == 0 {
		goto aL
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bO == 0 {
		goto aM
	}
	bP = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, bO, bP)
	a = m.M
	c = m.StepsLeft
	aM = bP
J:
	m.G0 = R + 16
	eO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP
	if aM != 0 {
		goto x
	}
	o = 0
	goto a
aL:
	aM = 0
	goto J
aM:
	aM = 1
	goto J
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aN
	bQ = aN
	goto aj
u:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fV
	goto x
F:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	bW = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(bW)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 2199023255552
	e1 = 25455664
	S = b - -64
	e2 = m.G0
	u = e2 - 16
	m.G0 = u
	aO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if bX == bW {
		goto aN
	}
	s = bX
aO:
	switch s {
	case 0, 9, 10, 11:
		goto aP
	case 1:
		goto aQ
	case 2, 3, 4:
		B = 0
		C = s
		goto c
	case 5, 6, 7:
		goto aR
	default:
	case 13, 14, 15:
		goto aS
	case 17, 18, 19:
		goto aT
	case 21, 22, 23:
		goto aU
	case 25, 26, 27:
		bZ = s
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	if an == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(an)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+4)))
	if fg&15 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	aQ = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fh
	aR = 0
	fi = m.G0
	n = fi - 16
	m.G0 = n
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[19])))
	cc = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cc
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+1004))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cd = n + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cd
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = fm
	ce = n + 12
	m.StepsLeft = c - 1
	fn = Fn5896(m, l0, al, ce, 6, 1)
	a = m.M
	c = m.StepsLeft
	fo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp
	if fn == aR {
		U = aR
		goto y
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cc
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+1212))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cd
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ft
	m.StepsLeft = c - 1
	fu = Fn5896(m, l0, al, ce, 7, 1)
	a = m.M
	c = m.StepsLeft
	fv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fw
	if fu == 0 {
		U = aR
		goto y
	}
	fx = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(ao)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(fB+56)))
	fC = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if fz != fC {
		U = ao
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(aS)+912))
	if I == 0 {
		goto r
	}
	T = I & -1048576
	fD = *(*int32)(unsafe.Add(a, uint32(T)))
	if fD == 0 {
		goto aW
	}
	fE = *(*int32)(unsafe.Add(a, uint32(I-8)))
	cf = fE & -4
aX:
	fF = *(*int32)(unsafe.Add(a, uint32(cf)))
	fG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fF)+8))))
	if fG == 0 {
		goto r
	}
	fH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(fH)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)+32))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+16)))
	if fI == 1 {
		goto aY
	}
aZ:
	fN = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO<<2)+uint32(_consts[18])))
	m.StepsLeft = c - 1
	Fn3508(m, fN, I, fP)
	a = m.M
	c = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(aS)+912)) = ao
	U = ao
y:
	m.G0 = n + 16
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	if U == 0 {
		goto aK
	}
	m.StepsLeft = c - 1
	Fn5903(m, l0, b+56)
	a = m.M
	c = m.StepsLeft
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fT
	goto u
c:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[54]))
	if b1 == b0 {
		aP = b0
		goto L
	}
	b2 = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(b1)+24))
	if e4 == b2 {
		aP = b2
		goto L
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if e5&128 != 0 {
		goto a0
	}
	b3 = 1
a1:
	aP = b3
L:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e7 = *(*int32)(unsafe.Add(a, uint32(b+188)))
	e8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = c - 1
	b4 = Fn5881(m, l0, e1, e6, e7, B, e8)
	a = m.M
	c = m.StepsLeft
	b5 = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b4
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u + 4
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b6
	if b4 != 0 {
		goto a2
	}
	b9 = b6
	ca = b5
	an = bV
a3:
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9
	m.G0 = u + 16
	goto aV
aR:
	B = 2
	C = s
	goto c
K:
	B = 16
	C = bZ
	goto c
aN:
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if 16 < uint32(bY) {
		bZ = 25
		goto K
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[16]))))
	s = e3
	goto aO
aU:
	B = 12
	C = s
	goto c
aT:
	B = 8
	C = s
	goto c
aQ:
	B = 7
	C = s
	goto c
aS:
	B = 6
	C = s
	goto c
aP:
	B = 4
	C = s
	goto c
a0:
	b3 = 2
	goto a1
a2:
	b7 = 1
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if e9 != 0 {
		am = b7
		goto z
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[54]))
	if b8 == 0 {
		goto M
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b8)+24))
	if fa == 0 {
		goto M
	}
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if fb&16 == 0 {
		am = b7
		goto z
	}
M:
	if aO == 0 {
		goto a4
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	am = fc & 1
z:
	m.StepsLeft = c - 1
	fd = Fn1633(m, l0, (C+aP)&255, am, u+12, aO)
	a = m.M
	c = m.StepsLeft
	fe = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b9 = ff
	ca = fe
	an = fd
	goto a3
a4:
	am = 0
	goto z
aW:
	cf = T + 32
	goto aX
aY:
	fJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+68))
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL+172)))
	if fK != fM {
		goto r
	}
	goto aZ
aI:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(V+24))))
	W = f3 & 1
	goto k
aJ:
	cj = *(*int32)(unsafe.Add(a, uint32(V)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+136))
	m.StepsLeft = c - 1
	f7 = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, cj, V)
	a = m.M
	c = m.StepsLeft
	W = f7
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bk = 0
	es = base.I64_reinterpret_f64(p)
	et = es & 9223372036854775807
	eu = 9218868437227405312
	if base.B2i32(base.F64_ge(p, float64(-2.147483648e+09)) == bk)|(base.B2i32(es == int64(-9223372036854775807-1))|base.B2i32(et == eu)|base.B2i32(uint64(eu) < uint64(et)))|(base.B2i32(base.F64_le(p, float64(2.147483647e+09)) == bk)|base.F64_ne(p, base.F64_trunc(p))) == bk {
		goto a5
	}
	if base.F64_ne(p, p) != 0 {
		goto a6
	}
	bK = p
a7:
	*(*float64)(unsafe.Add(a, uint32(ab - -64))) = bK
	ev = base.I64_reinterpret_f64(bK)
	if uint64(ev) < 18446743571198377984 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ev)&-1048576)))
	if l == 0 {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if da != ab {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if 7 <= uint32(ac) {
		goto a8
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l)+196))
	db = ir + ac
	if uint32(db) < 6 {
		goto A
	}
	bl = db
a9:
	dc = 6
	if uint32(dc) <= uint32(ac) {
		goto ba
	}
	bm = ac
bb:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = bm
	dd = 7
	if uint32(bl) <= uint32(dd) {
		goto bc
	}
	de = bl
bd:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = de - bm
N:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	ix = *(*int32)(unsafe.Add(a, uint32(df)))
	bn = *(*int32)(unsafe.Add(a, uint32(ix)))
	if base.B2i32(bn != 25515568)&base.B2i32(bn != 25515592) != 0 {
		goto O
	}
	bo = z + 16
	aK = *(*int64)(unsafe.Add(a, uint32(bo)))
	if aK&8192 != 0 {
		goto O
	}
	if base.B2i32(aK&1024 == 0) == 0 {
		goto be
	}
	if aK&4096 != 0 {
		goto P
	}
	ey = *(*int64)(unsafe.Add(a, uint32(z+40)))
	if ey&-4294967296 == -523986010112 {
		goto P
	}
	dy = base.I32_wrap_i64(ey)
	if dy != 0 {
		bu = dy
		goto bf
	}
P:
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[19])))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+448))
	bu = i7
bf:
	if bu != 0 {
		t = bu
		goto B
	}
	o = 0
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	co = 1
	if uint32(aT) <= uint32(co) {
		goto bg
	}
	cp = aT
bh:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = cp
	goto d
al:
	gb = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aT = gb
	goto Q
am:
	ga = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aT = ga + 1
	goto Q
bg:
	cp = co
	goto bh
an:
	m.StepsLeft = c - 1
	ge = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if ge == 0 {
		goto q
	}
	goto ao
ap:
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+272)) = uint8(cq)
	gi = *(*int32)(unsafe.Add(a, uint32(g)+252))
	gj = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(gi)+2284)), base.Ui32(cq)))
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn10874(m, aU, cs)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if gx != 1 {
		goto f
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ar&-1048576)))
	if gy != 0 {
		goto f
	}
	if ct != 0 {
		goto bi
	}
bj:
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = ar
	gA = *(*int32)(unsafe.Add(a, uint32(h)+172))
	gB = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(gA) < uint32(gB) {
		goto f
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+272)))
	if gC == 0 {
		goto bk
	}
bl:
	w = *(*int32)(unsafe.Add(a, uint32(h)+256))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+144))
	gF = *(*int32)(unsafe.Add(a, uint32(cz)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+968))
	if gG == 3 {
		goto R
	}
	gH = *(*int32)(unsafe.Add(a, uint32(w)+204))
	if gH != 99 {
		goto R
	}
	gI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w)+208)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aY = gJ - 1
	cA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if uint32(cA) <= uint32(aY) {
		goto bm
	}
	gK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(gK+aY<<2)))
	*(*int32)(unsafe.Add(a, uint32(w)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(w))) = gL - -1048576
	gM = *(*int32)(unsafe.Add(a, uint32(cz)))
	aZ = *(*int32)(unsafe.Add(a, uint32(gM)+68))
	gN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aZ)+1260)), base.Ui32(int32(1))))
	gO = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ)+1276)), uint32(gO))
	m.StepsLeft = c - 1
	Fn7353(m, aZ)
	a = m.M
	c = m.StepsLeft
R:
	goto f
as:
	if X != 3 {
		goto v
	}
	gv = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aW = gv + 3
	goto at
au:
	aX = cv
	goto av
aw:
	cx = cw
	goto ax
bi:
	m.StepsLeft = c - 1
	gz = Fn1126(m, h+160, h+188)
	a = m.M
	c = m.StepsLeft
	if gz == 0 {
		goto q
	}
	goto bj
bk:
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+272)) = uint8(cy)
	gD = *(*int32)(unsafe.Add(a, uint32(h)+252))
	gE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(gD)+2284)), base.Ui32(cy)))
	goto bl
bm:
	m.StepsLeft = c - 1
	Fn10874(m, aY, cA)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if l3 == 1 {
		goto b
	}
	cB = 1
	if uint32(D) <= uint32(cB) {
		goto bn
	}
	cC = D
bo:
	as = 24
	Y = 0
bp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cD = 16
	bG = *(*int64)(unsafe.Add(a, uint32(l2+as-cD)))
	*(*int64)(unsafe.Add(a, uint32(at+as+cD))) = bG
	if uint64(bG) < 18446743571198377984 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bG)&-1048576)))
	if e == 0 {
		goto h
	}
	Z = Y + 3
	cE = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if cE != at {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(Z) < uint32(N) {
		goto bq
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	cF = gQ + N
	if uint32(cF) < uint32(Z) {
		goto C
	}
	a0 = cF
br:
	if uint32(Z) < uint32(N) {
		goto bs
	}
	a1 = N
bt:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = a1
	cG = Y + 4
	if uint32(cG) < uint32(a0) {
		goto bu
	}
	cH = cG
bv:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = cH - a1
h:
	cL = Y + 1
	if cC != cL {
		as = as + 8
		Y = cL
		goto bp
	}
	goto b
bn:
	cC = cB
	goto bo
C:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if gR != 1 {
		goto h
	}
	gS = *(*int32)(unsafe.Add(a, uint32(at&-1048576)))
	if gS != 0 {
		goto h
	}
	if cE != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = at
	gU = *(*int32)(unsafe.Add(a, uint32(e)+172))
	gV = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(gU) < uint32(gV) {
		goto h
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	if gW == 0 {
		goto by
	}
bz:
	x = *(*int32)(unsafe.Add(a, uint32(e)+256))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+144))
	gZ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+968))
	if g0 == 3 {
		goto S
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if g1 != 99 {
		goto S
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x)+208)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	a2 = g3 - 1
	cK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if uint32(cK) <= uint32(a2) {
		goto bA
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+a2<<2)))
	*(*int32)(unsafe.Add(a, uint32(x)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(x))) = g5 - -1048576
	g6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g6)+68))
	g7 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a3)+1260)), base.Ui32(int32(1))))
	g8 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a3)+1276)), uint32(g8))
	m.StepsLeft = c - 1
	Fn7353(m, a3)
	a = m.M
	c = m.StepsLeft
S:
	goto h
bq:
	if uint32(Y+4) < uint32(N) {
		goto C
	}
	gP = *(*int32)(unsafe.Add(a, uint32(e)+196))
	a0 = gP + N
	goto br
bs:
	a1 = Z
	goto bt
bu:
	cH = a0
	goto bv
bw:
	m.StepsLeft = c - 1
	gT = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if gT == 0 {
		goto q
	}
	goto bx
by:
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+272)) = uint8(cI)
	gX = *(*int32)(unsafe.Add(a, uint32(e)+252))
	gY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(gX)+2284)), base.Ui32(cI)))
	goto bz
bA:
	m.StepsLeft = c - 1
	Fn10874(m, a2, cK)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if hb != 1 {
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(au&-1048576)))
	if hc != 0 {
		goto b
	}
	if cM != 0 {
		goto bB
	}
bC:
	*(*int64)(unsafe.Add(a, uint32(i)+192)) = 4294967299
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = au
	he = *(*int32)(unsafe.Add(a, uint32(i)+172))
	hf = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(he) < uint32(hf) {
		goto b
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+272)))
	if hg == 0 {
		goto bD
	}
bE:
	y = *(*int32)(unsafe.Add(a, uint32(i)+256))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+144))
	hj = *(*int32)(unsafe.Add(a, uint32(cS)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+968))
	if hk == 3 {
		goto T
	}
	hl = *(*int32)(unsafe.Add(a, uint32(y)+204))
	if hl != 99 {
		goto T
	}
	hm = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y)+208)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(y)+20))
	a8 = hn - 1
	cT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(cT) <= uint32(a8) {
		goto bF
	}
	ho = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(ho+a8<<2)))
	*(*int32)(unsafe.Add(a, uint32(y)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(y))) = hp - -1048576
	hq = *(*int32)(unsafe.Add(a, uint32(cS)))
	a9 = *(*int32)(unsafe.Add(a, uint32(hq)+68))
	hr = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a9)+1260)), base.Ui32(int32(1))))
	hs = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a9)+1276)), uint32(hs))
	m.StepsLeft = c - 1
	Fn7353(m, a9)
	a = m.M
	c = m.StepsLeft
T:
	goto b
az:
	if aa != 4 {
		goto w
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	a6 = g9 + 4
	goto aA
aB:
	a7 = cO
	goto aC
aD:
	cQ = cP
	goto aE
bB:
	m.StepsLeft = c - 1
	hd = Fn1126(m, i+160, i+188)
	a = m.M
	c = m.StepsLeft
	if hd == 0 {
		goto q
	}
	goto bC
bD:
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+272)) = uint8(cR)
	hh = *(*int32)(unsafe.Add(a, uint32(i)+252))
	hi = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hh)+2284)), base.Ui32(cR)))
	goto bE
bF:
	m.StepsLeft = c - 1
	Fn10874(m, a8, cT)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if 18446743536838639615 < uint64(aj) {
		p = float64(0)
		goto l
	}
	if uint64(aj) < 18446743528248705024 {
		goto bG
	}
	L = base.F64_convert_i32_s(base.I32_wrap_i64(aj))
bH:
	if base.F64_eq(L, float64(0)) != 0 {
		bJ = float64(0)
		goto V
	}
	if base.F64_eq(L, L) != 0 {
		goto bI
	}
	ez = float64(0)
bJ:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(L)&9223372036854775807) {
		bJ = ez
		goto V
	}
	bJ = base.F64_add(base.F64_trunc(L), float64(0))
V:
	eA = base.F64_sub(bJ, base.F64_convert_i32_u(D))
	eB = float64(0)
	if base.F64_gt(eA, eB) != 0 {
		goto bK
	}
	eC = eB
bL:
	p = eC
	goto l
W:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	im = *(*int32)(unsafe.Add(a, uint32(b)+48))
	in = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(im))) = in
	io = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(io))) = ip
	aj = kA
	goto U
bM:
	p = base.F64_convert_i32_u(c3 - D)
	goto l
G:
	if ba != 25455664 {
		goto X
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	if cU != hV {
		goto X
	}
	ky = *(*int64)(unsafe.Add(a, uint32(av - -64)))
	aj = ky
	goto U
aF:
	c2 = base.I32_wrap_i64(int64(uint64(aJ) >> 16))
bN:
	c3 = c2 & 65535
	if uint32(D) < uint32(c3) {
		goto bM
	}
	p = float64(0)
	goto l
H:
	if bi == 0 {
		goto bO
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bi)+52))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+8))
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(hS)+28)))
	c2 = hT
	goto bN
I:
	hP = *(*int32)(unsafe.Add(a, uint32(l1)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP+32)))
	bi = hQ
	goto H
aG:
	hu = m.G0
	k = hu - 48
	m.G0 = k
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hv = *(*int32)(unsafe.Add(a, uint32(l1)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	aw = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(aw)+792))
	*(*int32)(unsafe.Add(a, uint32(aw)+792)) = hy + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aw
	hz = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = hz
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(cV+16))))
	if hA&8 != 0 {
		goto bP
	}
bQ:
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k + 12
	be = hB
	bf = l0 + 24
	bg = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(bf))) = be
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bb
	if bb != 0 {
		goto bR
	}
	c0 = 0
bS:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c0
	if bh != 0 {
		goto bT
	}
bU:
	m.G0 = k + 48
	if bg != 0 {
		goto I
	}
	o = 0
	goto a
bV:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	cW = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cW
	bc = base.I32_wrap_i64(eq)
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bc
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cX
	if bc == 0 {
		goto bX
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn5688(m, k+32, hC, bc)
	a = m.M
	c = m.StepsLeft
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if hD == 0 {
		goto bV
	}
	er = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = er
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hE = *(*int32)(unsafe.Add(a, uint32(cY)+376))
	hF = *(*int32)(unsafe.Add(a, uint32(cY)+372))
	*(*int64)(unsafe.Add(a, uint32(k))) = er
	m.StepsLeft = c - 1
	cZ = Fn3242(m, hE, l0, hF+8, k, l1)
	a = m.M
	c = m.StepsLeft
	if cZ == 0 {
		goto Z
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(hG+32)))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+41)))
	if hH&236 != 0 {
		goto Z
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	*(*int32)(unsafe.Add(a, uint32(bd)+44)) = hI | 16384
Z:
	hJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = hK
	bf = hJ
	bg = cZ
	goto Y
bP:
	eq = *(*int64)(unsafe.Add(a, uint32(cV+48)))
	if eq&-4294967296 == -489626271744 {
		goto bW
	}
	goto bQ
bX:
	be = cX
	bf = cW
	bg = 0
	goto Y
bR:
	hL = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	c0 = hL
	goto bS
bT:
	hM = *(*int32)(unsafe.Add(a, uint32(bh)+792))
	*(*int32)(unsafe.Add(a, uint32(bh)+792)) = hM - 1
	goto bU
bO:
	o = 0
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l0 + 48
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[19])))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hZ
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 180
	bj = b + 188
	m.StepsLeft = c - 1
	h0 = Fn6849(m, l0, l1, bj, b+47)
	a = m.M
	c = m.StepsLeft
	if h0 == 0 {
		ik = *(*int32)(unsafe.Add(a, uint32(b)+180))
		il = *(*int32)(unsafe.Add(a, uint32(b)+184))
		*(*int32)(unsafe.Add(a, uint32(ik))) = il
		o = 0
		goto a
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if h1 == 0 {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	c4 = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c5 = b + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h4
	kz = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kz | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	c6 = b + 72
	c7 = b + 56
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(h8)+20))
	if c8 != 0 {
		goto bZ
	}
b0:
	m.StepsLeft = c - 1
	h9 = Fn6978(m, l0, l1, c6, bj, c7)
	a = m.M
	c = m.StepsLeft
	ia = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ib
	if h9 == 0 {
		goto aa
	}
	goto W
bY:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h3
	p = float64(0)
	goto l
aa:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ij
	o = 0
	goto a
b1:
	m.StepsLeft = c - 1
	ic = m.T0[c9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, c6, bj, c7)
	a = m.M
	c = m.StepsLeft
	id = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(id))) = ie
	if ic != 0 {
		goto W
	}
	goto aa
bZ:
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if c9 != 0 {
		goto b1
	}
	goto b0
bG:
	L = base.F64_reinterpret_i64(aj)
	goto bH
bI:
	ez = L
	goto bJ
bK:
	eC = eA
	goto bL
a5:
	*(*int64)(unsafe.Add(a, uint32(ab - -64))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(p)) | -541165879296
	goto N
a6:
	bK = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a7
b2:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto N
A:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if is != 1 {
		goto g
	}
	it = *(*int32)(unsafe.Add(a, uint32(ab&-1048576)))
	if it != 0 {
		goto g
	}
	if da != 0 {
		goto b3
	}
b4:
	*(*int64)(unsafe.Add(a, uint32(l)+192)) = 4294967302
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = ab
	iv = *(*int32)(unsafe.Add(a, uint32(l)+172))
	iw = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(iv) < uint32(iw) {
		goto g
	}
	m.StepsLeft = c - 1
	Fn3388(m, l, 21)
	a = m.M
	c = m.StepsLeft
	goto g
a8:
	if ac != 7 {
		goto A
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l)+196))
	bl = iq + 7
	goto a9
ba:
	bm = dc
	goto bb
bc:
	de = dd
	goto bd
b3:
	m.StepsLeft = c - 1
	iu = Fn1126(m, l+160, l+188)
	a = m.M
	c = m.StepsLeft
	if iu == 0 {
		goto b2
	}
	goto b4
ab:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(kq))) = kr
	o = 0
	goto a
i:
	if K == 0 {
		goto b5
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn11190(m, ko, K, 4294967303, 8, 7, -489626271744, 72)
	a = m.M
	c = m.StepsLeft
	kp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = kp
	goto a
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	jy = *(*int32)(unsafe.Add(a, uint32(t)))
	dH = jy & 8
	if dH == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	jz = *(*int32)(unsafe.Add(a, uint32(aA)+1988))
	if jz == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aA)+1984))
	dI = -2
	dJ = t * -480352335
	if uint32(dJ) <= 1 {
		goto b7
	}
	aB = dJ & dI
b8:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1976)))
	aC = int32(uint32(aB) >> (uint(dK) % 32))
	bv = *(*int32)(unsafe.Add(a, uint32(ag+aC<<2)))
	if bv == 0 {
		goto m
	}
	dL = 32 - dK
	if ag != 0 {
		goto b9
	}
	dM = 0
ca:
	bw = ag + dM<<2
	if aB == bv&-2 {
		goto cb
	}
cc:
	dN = -1
	dO = int32(int64(dN<<(uint(dL)%32)) ^ int64(dN))
	dP = dO & (aC + 1)
	dQ = *(*int32)(unsafe.Add(a, uint32(ag+dP<<2)))
	if dQ == 0 {
		goto m
	}
	bx = dQ
	by = 2
	aD = dP
cd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aB == bx&-2 {
		goto ce
	}
cf:
	dR = (by + aD) & dO
	dS = *(*int32)(unsafe.Add(a, uint32(ag+dR<<2)))
	if dS != 0 {
		bx = dS
		by = by + 1
		aD = dR
		goto cd
	}
m:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25954156
	bz = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	dV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 | dV
	q = b - -64
	jD = 8628678
	dW = q + 4
	P = *(*int32)(unsafe.Add(a, uint32(q)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if jE == dV {
		goto cg
	}
	jM = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(jM-P) <= 5 {
		goto ch
	}
	dZ = P
ci:
	d0 = dZ + 6
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d0
	if uint32(P) <= uint32(d0) {
		goto cj
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if bn != 25455664 {
		goto ac
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if df != i9 {
		goto ac
	}
	kC = *(*int64)(unsafe.Add(a, uint32(z+72)))
	bI = kC
ck:
	if bI&-4294967296 != -489626271744 {
		goto cl
	}
	t = base.I32_wrap_i64(bI)
	goto B
be:
	dg = 0
	ew = *(*int64)(unsafe.Add(a, uint32(z+40)))
	if ew&-4294967296 != -523986010112 {
		goto cm
	}
	ax = dg
cn:
	if aK&7 == 4 {
		goto co
	}
	dh = 2
cp:
	ad = 0
	iy = m.G0
	d = iy - 128
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25954156
	bp = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	di = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 | di
	if dh == di {
		goto cq
	}
	m.StepsLeft = c - 1
	iA = Fn1158(m, d+12, 8628268)
	a = m.M
	c = m.StepsLeft
	if iA == 0 {
		E = ad
		goto n
	}
cr:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if iB&16 == 0 {
		goto cs
	}
	dk = ax
ct:
	m.StepsLeft = c - 1
	iD = Fn1104(m, d+12, dk)
	a = m.M
	c = m.StepsLeft
	if iD == 0 {
		E = ad
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	if dl == ay {
		goto cu
	}
	dm = dl - ay
	dn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if iI == 1 {
		goto cv
	}
	m.StepsLeft = c - 1
	iK = Fn6721(m, do, dn+ay<<1, dm)
	a = m.M
	c = m.StepsLeft
	dp = iK
cw:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = iL
	E = dp
n:
	iM = *(*int32)(unsafe.Add(a, uint32(d)+116))
	switch iM - 1 {
	case 0:
		goto cx
	case 1:
		goto cy
	default:
	}
D:
	m.G0 = d + 128
	if E == 0 {
		o = dg
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(E) | -489626271744
	ae = 3
	dt = z + 40
	ex = *(*int64)(unsafe.Add(a, uint32(dt)))
	if uint64(ex) < 18446743571198377984 {
		goto o
	}
	af = base.I32_wrap_i64(ex)
	az = af & -1048576
	iN = *(*int32)(unsafe.Add(a, uint32(az)))
	if iN != 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(az)+32))
	iO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq)+8))))
	if iO == 0 {
		goto o
	}
	iP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az+int32(uint32(af)>>6)&16380-192)))))
	if int32(uint32(iP)>>(uint(int32(uint32(af)>>3))%32))&1 != 0 {
		goto o
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	if iQ == 1 {
		goto cz
	}
cA:
	iV = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(af&-4096)+4)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW<<2)+uint32(_consts[18])))
	m.StepsLeft = c - 1
	Fn3508(m, iV, af, iX)
	a = m.M
	c = m.StepsLeft
o:
	bH = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	*(*int64)(unsafe.Add(a, uint32(dt))) = bH
	if uint64(bH) < 18446743571198377984 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bH)&-1048576)))
	if j == 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if du != z {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(ae) < uint32(O) {
		goto cB
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(j)+196))
	dw = iZ + O
	if uint32(dw) < uint32(ae) {
		goto E
	}
	br = 4
	bs = dw
cC:
	if uint32(ae) < uint32(O) {
		goto cD
	}
	bt = O
cE:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = bt
	if uint32(br) < uint32(bs) {
		goto cF
	}
	dx = br
cG:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = dx - bt
cH:
	kB = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = kB&4294966271 | -541165879296
	t = E
	goto B
cm:
	ax = base.I32_wrap_i64(ew)
	goto cn
co:
	dh = 1
	goto cp
cq:
	m.StepsLeft = c - 1
	iz = Fn1158(m, d+12, 8628273)
	a = m.M
	c = m.StepsLeft
	if iz != 0 {
		goto cr
	}
	E = ad
	goto n
cs:
	iC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	dj = Fn5955(m, ax, iC)
	a = m.M
	c = m.StepsLeft
	if dj == 0 {
		E = ad
		goto n
	}
	dk = dj
	goto ct
cu:
	iE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+112))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[19])))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+448))
	E = iH
	goto n
cv:
	m.StepsLeft = c - 1
	iJ = Fn6720(m, do, ay+dn, dm)
	a = m.M
	c = m.StepsLeft
	dp = iJ
	goto cw
ad:
	m.StepsLeft = c - 1
	Fn1062(m, ds)
	a = m.M
	c = m.StepsLeft
	goto D
cy:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dr == bp {
		goto D
	}
	ds = dr
	goto ad
cx:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dq != bp {
		ds = dq
		goto ad
	}
	goto D
cz:
	iR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+68))
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT+172)))
	if iS != iU {
		goto o
	}
	goto cA
cI:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto cH
E:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if i0 != 1 {
		goto j
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if i1 != 0 {
		goto j
	}
	if du != 0 {
		goto cJ
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = z
	i3 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(i3) < uint32(i4) {
		goto j
	}
	m.StepsLeft = c - 1
	Fn3388(m, j, 21)
	a = m.M
	c = m.StepsLeft
	goto j
cB:
	dv = 4
	if uint32(dv) < uint32(O) {
		goto E
	}
	iY = *(*int32)(unsafe.Add(a, uint32(j)+196))
	br = dv
	bs = iY + O
	goto cC
cD:
	bt = ae
	goto cE
cF:
	dx = bs
	goto cG
cJ:
	m.StepsLeft = c - 1
	i2 = Fn1126(m, j+160, j+188)
	a = m.M
	c = m.StepsLeft
	if i2 == 0 {
		goto cI
	}
	goto cK
ac:
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dz = 48
	dA = b + dz
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	dB = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[19])))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+1212))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dB
	kD = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b - -64
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kD | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	je = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l0 + dz
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jd
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = je
	dC = b + 188
	dD = b + 72
	dE = b + 56
	jf = *(*int32)(unsafe.Add(a, uint32(l1)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	dF = *(*int32)(unsafe.Add(a, uint32(ji)+20))
	if dF != 0 {
		goto cL
	}
cM:
	m.StepsLeft = c - 1
	jj = Fn6978(m, l0, l1, dD, dC, dE)
	a = m.M
	c = m.StepsLeft
	jk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jn
	if jj == 0 {
		goto ab
	}
cN:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(jt))) = ju
	bI = kE
	goto ck
cO:
	m.StepsLeft = c - 1
	jo = m.T0[dG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, dD, dC, dE)
	a = m.M
	c = m.StepsLeft
	jp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	js = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(jr))) = js
	if jo == 0 {
		goto ab
	}
	goto cN
cL:
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	if dG != 0 {
		goto cO
	}
	goto cM
cl:
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[19])))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+112))
	K = jx
	goto i
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto m
b7:
	aB = dI
	goto b8
b9:
	dM = int32(1) << (uint(dL) % 32)
	goto ca
ae:
	if uint32(dT) < 2 {
		goto m
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bw+dU<<3)+4))
	K = jC
	goto i
cb:
	jA = *(*int32)(unsafe.Add(a, uint32(bw+aC<<3)))
	if jA == t {
		dT = bv
		dU = aC
		goto ae
	}
	goto cc
ce:
	jB = *(*int32)(unsafe.Add(a, uint32(bw+aD<<3)))
	if jB == t {
		dT = bx
		dU = aD
		goto ae
	}
	goto cf
p:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	switch kn - 1 {
	case 0:
		goto cP
	case 1:
		goto cQ
	default:
		K = G
		goto i
	}
s:
	if aF == 0 {
		G = aE
		goto p
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if jV&16 == 0 {
		goto cR
	}
	A = t
cS:
	f = b - -64
	bA = f + 4
	jX = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if jX != 1 {
		goto af
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if d4&1024 != 0 {
		goto cT
	}
	m.StepsLeft = c - 1
	j4 = Fn5134(m, f)
	a = m.M
	c = m.StepsLeft
	if j4 != 0 {
		goto af
	}
	F = 0
e:
	if F == 0 {
		G = aE
		goto p
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if eg == aI {
		goto cU
	}
	eh = eg - aI
	ei = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if kj == 1 {
		goto cV
	}
	m.StepsLeft = c - 1
	kl = Fn6721(m, ej, ei+aI<<1, eh)
	a = m.M
	c = m.StepsLeft
	ek = kl
cW:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = km
	ai = ek
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	el = 0
	if base.B2i32(dH == el)|base.B2i32(ai == el) != 0 {
		G = ai
		goto p
	}
	em = b + 48
	m.StepsLeft = c - 1
	Fn5402(m, aA+1976, em, em, b+180)
	a = m.M
	c = m.StepsLeft
	G = ai
	goto p
cg:
	jF = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(jF) < uint32(P+6) {
		goto cY
	}
	dX = P
cZ:
	jI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dY = dX + jI
	jJ = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
	*(*uint16)(unsafe.Add(a, uint32(dY)+4)) = uint16(jJ)
	jK = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(dY))) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = jL + 6
	aF = 1
	goto s
cY:
	m.StepsLeft = c - 1
	jG = Fn1105(m, dW, 6)
	a = m.M
	c = m.StepsLeft
	if jG != 0 {
		jH = *(*int32)(unsafe.Add(a, uint32(q)+16))
		dX = jH
		goto cZ
	}
	aF = 0
	goto s
ch:
	m.StepsLeft = c - 1
	jN = Fn1106(m, dW, 6)
	a = m.M
	c = m.StepsLeft
	if jN != 0 {
		jO = *(*int32)(unsafe.Add(a, uint32(q)+16))
		dZ = jO
		goto ci
	}
	aF = 0
	goto s
cj:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if d1 != 0 {
		goto c0
	}
	d2 = 2
c1:
	Q = P<<1 + d2
	jP = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(jP)
	jQ = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(jQ)
	jR = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(jR)
	jS = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint16)(unsafe.Add(a, uint32(Q)+6)) = uint16(jS)
	jT = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint16)(unsafe.Add(a, uint32(Q)+8)) = uint16(jT)
	jU = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	*(*uint16)(unsafe.Add(a, uint32(Q)+10)) = uint16(jU)
	aF = 1
	goto s
c0:
	d2 = d1
	goto c1
cR:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	d3 = Fn5955(m, t, jW)
	a = m.M
	c = m.StepsLeft
	if d3 == 0 {
		G = aE
		goto p
	}
	A = d3
	goto cS
af:
	j5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if d8&64 != 0 {
		goto c2
	}
	aG = j5
c3:
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if d8&1024 != 0 {
		goto c4
	}
	ka = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(ka) < uint32(r+J) {
		goto c5
	}
	ee = J
c6:
	ef = r << 1
	if ef != 0 {
		goto c7
	}
c8:
	ke = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ke + r
c9:
	F = 1
	goto e
cT:
	jY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(jZ) < uint32(d5+ah) {
		goto da
	}
	d6 = d5
db:
	if ah != 0 {
		goto dc
	}
dd:
	j3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j3 + ah
	F = 1
	goto e
da:
	m.StepsLeft = c - 1
	j0 = Fn1105(m, bA, ah)
	a = m.M
	c = m.StepsLeft
	if j0 != 0 {
		j1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
		d6 = j1
		goto db
	}
	F = 0
	goto e
dc:
	j2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d4&64 != 0 {
		goto de
	}
	d7 = jY
df:
	base.MemoryCopy(m, j2+d6, d7, ah)
	goto dd
de:
	d7 = A + 8
	goto df
c2:
	aG = A + 8
	goto c3
dg:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	j6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(j6-J) < uint32(r) {
		goto dh
	}
	d9 = J
di:
	bB = d9 + r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bB
	if uint32(bB) < uint32(J) {
		goto dg
	}
	if aG != 0 {
		goto dj
	}
	aH = 1
dk:
	ea = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ea != 0 {
		goto dl
	}
	eb = 2
dm:
	ec = J<<1 + eb
	if uint32(r) <= 15 {
		goto dn
	}
	m.StepsLeft = c - 1
	Fn315(m, aH, r, ec, bB-J)
	a = m.M
	c = m.StepsLeft
	F = 1
	goto e
dh:
	m.StepsLeft = c - 1
	j7 = Fn1106(m, bA, r)
	a = m.M
	c = m.StepsLeft
	if j7 != 0 {
		j8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
		d9 = j8
		goto di
	}
	F = 0
	goto e
dj:
	aH = aG
	goto dk
dl:
	eb = ea
	goto dm
dn:
	if r == 0 {
		goto do
	}
	bC = ec
	bD = aH
dp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	*(*uint16)(unsafe.Add(a, uint32(bC))) = uint16(j9)
	ed = bD + 1
	if uint32(ed) < uint32(aH+r) {
		bC = bC + 2
		bD = ed
		goto dp
	}
	goto c9
do:
	F = 1
	goto e
c5:
	m.StepsLeft = c - 1
	kb = Fn1106(m, bA, r)
	a = m.M
	c = m.StepsLeft
	if kb != 0 {
		kc = *(*int32)(unsafe.Add(a, uint32(f)+16))
		ee = kc
		goto c6
	}
	F = 0
	goto e
c7:
	kd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, kd+ee<<1, aG, ef)
	goto c8
cU:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+112))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[19])))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+448))
	ai = ki
	goto cX
cV:
	m.StepsLeft = c - 1
	kk = Fn6720(m, ej, aI+ei, eh)
	a = m.M
	c = m.StepsLeft
	ek = kk
	goto cW
ag:
	m.StepsLeft = c - 1
	Fn1062(m, ep)
	a = m.M
	c = m.StepsLeft
	K = G
	goto i
cQ:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if eo == bz {
		K = G
		goto i
	}
	ep = eo
	goto ag
cP:
	en = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if en != bz {
		ep = en
		goto ag
	}
	K = G
	goto i
b5:
	o = 0
	goto a
}
func Fn5498(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gu, t, l, gv, d, gw, gx, h, a0, gy, cp, gz, gA, gB, gC, gD int32
	var cq, gE, gF, gG, cr, gH, gI, gJ, gK, gL, gM, i, a1, gN, cs, gO int32
	var gP, gQ, gR, gS, ct, gT, gU, gV, cu, gW, gX, gY, gZ, g0, cv, g1 int32
	var a2, cw, g2, g3, cx, cy, g4, a3, cz, ap, g5, g6, g7, cA, cB, a4 int32
	var g8, g9, ha, hb, cC, hc, a5, cD, e, hd, he, g, hf, hg, hh, hi int32
	var a6, cE, aq, hj, hk, hl, cF, cG, a7, hm, hn, ho, hp, a8, cH, ar int32
	var hq, hr, hs, cI, cJ, a9, ht, hu, hv, hw, hx, hy, ba, cK, as, hz int32
	var hA, hB, cL, cM, bb, hC, hD, hE, hF, hG, hH, hI, cN, F, G, hJ int32
	var L, cO, cP, at, cQ, au, bc, cR, cS, bd, hK, cT, cU, cV, cW, av int32
	var be, bf, hL, cX, cY, cZ, c0, hM, x, c1, hN, hO, hP, hQ, y, c2 int32
	var hR, c3, c4, c5, N, O, hS, hT, bg, bh, c, j, hU, hV, bi, c6 int32
	var hW, H, hX, c7, bj, bk, aw, hY, I, bl, hZ, ax, P, c8, bm, h0 int32
	var c9, Q, ay, da, h1, h2, h3, h4, db, dc, h5, dd, h6, de, h7, bn int32
	var df, v, dg, h8, R, bo, bp, h9, ia, dh, ib, bq, di, dj, k, dk int32
	var br, ic, bs, dl, dm, dn, do, dp, dq, bt, dr, id, z, w, az, ds int32
	var bu, ie, ig, ih, ii, ij, ik, il, im, in, dt, bv, du, S, io, ip int32
	var n, iq, T, dv, bw, dw, aA, dx, dy, dz, dA, bx, dB, dC, dD, ir int32
	var dE, dF, dG, dH, dI, by, bz, bA, dJ, is, dK, dL, dM, bB, bC, dN int32
	var it, iu, dO, dP, iv, iw, aB, ix, iy, bD, iz, iA, iB, dQ, iC, dR int32
	var bE, iD, dS, aC, dT, iE, bF, dU, U, iF, iG, o, iH, V, dV, bG int32
	var dW, aD, dX, dY, dZ, d0, bH, d1, d2, d3, iI, d4, d5, d6, d7, d8 int32
	var bI, bJ, bK, d9, iJ, ea, eb, ec, bL, bM, ed, iK, iL, ee, ef, iM int32
	var iN, aE, iO, eg, u, iP, aF, W, iQ, aG, iR, aH, iS, bN, eh, J int32
	var iT, A, X, iU, iV, ei, iW, iX, iY, ej, iZ, i0, i1, i2, i3, i4 int32
	var i5, ek, Y, i6, i7, p, i8, Z, el, bO, em, aI, en, eo, ep, eq int32
	var bP, er, es, et, i9, eu, ev, ew, ex, ey, bQ, bR, bS, ez, ja, eA int32
	var eB, eC, bT, bU, eD, jb, jc, eE, eF, jd, je, aJ, jf, eG, jg, jh int32
	var aK, ji, eH, eI, bV, eJ, aa, jj, eK, ab, jk, jl, q, jm, ac, eL int32
	var bW, eM, aL, eN, eO, eP, eQ, bX, eR, eS, eT, jn, eU, eV, eW, eX int32
	var eY, bY, bZ, b0, eZ, jo, e0, e1, e2, b1, b2, e3, jp, jq, e4, e5 int32
	var jr, js, aM, jt, e6, ju, jv, jw, b3, jx, e7, aN, e8, jy, e9, fa int32
	var fb, fc, f, jz, ad, jA, ae, fd, fe, ff, jB, fg, jC, jD, jE, jF int32
	var af, ag, fh, fi, fj, jG, fk, jH, jI, jJ, jK, ah, ai, fl, fm, fn int32
	var jL, fo, jM, jN, jO, B, fp, C, fq, D, fr, jP, b4, E, aj, jQ int32
	var jR, fs, jS, jT, jU, ft, jV, jW, jX, jY, jZ, j0, j1, fu, fv, j2 int32
	var j3, j4, aO, j5, j6, j7, b5, j8, fw, fx, aP, fy, j9, b6, fz, ak int32
	var ka, kb, r, kc, al, fA, b7, fB, aQ, fC, fD, fE, fF, b8, fG, fH int32
	var fI, kd, fJ, fK, fL, fM, fN, b9, ca, cb, fO, ke, fP, fQ, fR, cc int32
	var cd, fS, kf, kg, fT, fU, kh, ki, aR, kj, fV, kk, kl, km, aS, ce int32
	var kn, ko, fW, aT, kp, fX, fY, K, fZ, cf, kq, cg, kr, ks, kt, f0 int32
	var ku, kv, kw, aU, ch, kx, ky, aV, kz, kA, kB, f1, am, f2, kC, kD int32
	var s, kE, an, f3, ci, f4, aW, f5, f6, f7, f8, cj, f9, ga, gb, kF int32
	var gc, gd, ge, gf, gg, ck, cl, cm, gh, kG, gi, gj, gk, cn, co, gl int32
	var kH, kI, gm, gn, kJ, kK, aX, kL, aY, kM, gp, aZ, kN, gq int32
	var kO, gr, kP, kQ, gs, kR, kS, ao, gt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gz, gG, gO, gV, hT, ix, iB, iO, jf, jh, jt, jv, jw, j4, j7, kj
	_, _, _, _, _ = kl, kt, kv, kB, kL
	gu = m.G0
	t = gu - 16
	m.G0 = t
	l = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	if l != 0 {
		goto H
	}
	c = l0
	j = t
I:
	hU = *(*int32)(unsafe.Add(a, uint32(c)+796))
	if hU != 0 {
		goto J
	}
K:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+840)))
	if h2 != 1 {
		goto k
	}
	h3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+840)) = uint8(h3)
	m.StepsLeft = b - 1
	Fn5499(m, c, 2)
	a = m.M
	b = m.StepsLeft
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+824))
	if h4 != 0 {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+832))
	if db&1 == 0 {
		goto k
	}
	if db&4 != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 0
	m.StepsLeft = b - 1
	Fn6513(m, c)
	a = m.M
	b = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(dd)+720))
	*(*int32)(unsafe.Add(a, uint32(dd)+720)) = h6 - 1
k:
	de = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(de)+704))
	*(*int32)(unsafe.Add(a, uint32(de)+704)) = h7 - 1
	bn = *(*int32)(unsafe.Add(a, uint32(c)+1164))
	df = *(*int32)(unsafe.Add(a, uint32(c)+1168))
	if df != 0 {
		goto N
	}
	bq = bn
O:
	if c+1176 != bq {
		goto P
	}
Q:
	di = *(*int32)(unsafe.Add(a, uint32(c)+896))
	*(*int32)(unsafe.Add(a, uint32(c)+896)) = 0
	if di != 0 {
		goto R
	}
S:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+864))
	if dj != 0 {
		goto T
	}
U:
	k = *(*int32)(unsafe.Add(a, uint32(c)+844))
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = 0
	if k != 0 {
		goto V
	}
W:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+820))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+824))
	if dr != 0 {
		goto X
	}
	bD = bt
Y:
	switch bD {
	case 0, 8:
		goto Z
	default:
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+816))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+828))
	iB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(iz)+48)), base.Ui32(iA<<3)))
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
Z:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+788))
	*(*int32)(unsafe.Add(a, uint32(c)+788)) = 0
	if dQ != 0 {
		goto aa
	}
ab:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+752))
	if dR != 0 {
		goto ac
	}
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+672))
	if bE != 0 {
		goto ae
	}
af:
	u = *(*int32)(unsafe.Add(a, uint32(c)+656))
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 0
	if u != 0 {
		goto ag
	}
ah:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+624))
	if b3 != 0 {
		goto ai
	}
aj:
	f = c + 564
	jz = m.G0
	ad = jz - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	jA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if jA != 0 {
		goto o
	}
ak:
	jF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if jF != 0 {
		goto al
	}
am:
	jK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if jK != 0 {
		goto an
	}
ao:
	m.G0 = ad + 16
	B = *(*int32)(unsafe.Add(a, uint32(c)+580))
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 0
	if B != 0 {
		goto ap
	}
aq:
	C = *(*int32)(unsafe.Add(a, uint32(c)+572))
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = 0
	if C != 0 {
		goto ar
	}
as:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if D != 0 {
		goto at
	}
au:
	jP = m.G1
	b4 = 560
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+b4)))
	if E == 0 {
		goto h
	}
	aj = E & -1048576
	jQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if jQ == 0 {
		goto aw
	}
	jR = *(*int32)(unsafe.Add(a, uint32(E-8)))
	fs = jR & -4
ax:
	jS = *(*int32)(unsafe.Add(a, uint32(fs)))
	jT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jS)+8))))
	if jT == 0 {
		goto h
	}
	jU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(E)>>6)&16380-192)))))
	if int32(uint32(jU)>>(uint(int32(uint32(E)>>3))%32))&1 != 0 {
		goto h
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+16)))
	if jV == 1 {
		goto ay
	}
az:
	jZ = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(E&-4096)+4)))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, jZ, E, j1)
	a = m.M
	b = m.StepsLeft
h:
	fu = b4 - 4
	if fu != 304 {
		b4 = fu
		goto av
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if fv != 0 {
		goto aA
	}
aB:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	if aO != 0 {
		goto aC
	}
aD:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if b5 != 0 {
		goto aE
	}
aF:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if km != 0 {
		goto p
	}
	aS = c + 156
	ce = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ce == aS {
		goto p
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(kn))) = ce
	ko = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = ko
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aS
p:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25457236
	fW = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if fW != 4 {
		goto aG
	}
aH:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aT != 0 {
		goto aI
	}
aJ:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if kw != 0 {
		goto q
	}
	aU = c + 92
	ch = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ch == aU {
		goto q
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(kx))) = ch
	ky = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = ky
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aU
q:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	if aV != 0 {
		goto aK
	}
aL:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if f1 == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(f1&-1048576)))
	if am == 0 {
		goto f
	}
	f2 = c + 72
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f2
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(am)+273)))
	if kC != 1 {
		goto f
	}
	kD = *(*int32)(unsafe.Add(a, uint32(am)+156))
	if f2 == kD {
		goto aM
	}
	s = am + 128
	kE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if kE == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)+8))
	f3 = -2
	ci = *(*int32)(unsafe.Add(a, uint32(j+4)))
	f4 = ci * -480352335
	if uint32(f4) <= 1 {
		goto aN
	}
	aW = f4 & f3
aO:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	f6 = int32(uint32(aW) >> (uint(f5) % 32))
	f7 = f6 << 2
	f8 = an + f7
	cj = *(*int32)(unsafe.Add(a, uint32(f8)))
	if cj == 0 {
		goto f
	}
	f9 = 32 - f5
	if an != 0 {
		goto aP
	}
	ga = 0
aQ:
	gb = an + ga<<2
	if aW == cj&-2 {
		goto aR
	}
aS:
	gc = -1
	gd = int32(int64(gc<<(uint(f9)%32)) ^ int64(gc))
	ge = gd & (f6 + 1)
	gf = an + ge<<2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if gg == 0 {
		goto f
	}
	ck = 2
	cl = gg
	cm = ge
	gh = gf
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == cl&-2 {
		goto aU
	}
aV:
	gi = (ck + cm) & gd
	gj = an + gi<<2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	if gk != 0 {
		ck = ck + 1
		cl = gk
		cm = gi
		gh = gj
		goto aT
	}
f:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aY == 0 {
		goto r
	}
	kM = *(*int32)(unsafe.Add(a, uint32(aY)))
	gp = kM - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gp
	if gp != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aZ == 0 {
		goto s
	}
	kN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gq = kN - 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gq
	if gq != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
H:
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = gv + 752
	gw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gw == 0 {
		goto aW
	}
aX:
	gL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if gL != 42 {
		goto aY
	}
aZ:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+56)))
	if g0 != 0 {
		N = l0
		O = t
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if cv == 0 {
		N = l0
		O = t
		goto i
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l)+80))
	a2 = g1
	cw = cv << 2
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+132)))
	if g3&1 == 0 {
		goto a1
	}
	g4 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(g4)
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+64))
	if a3 != 0 {
		goto a2
	}
a3:
	cC = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if cC == 0 {
		N = l0
		O = t
		goto i
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l)+80))
	a5 = hc
	cD = cC << 2
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(a5)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+132)))
	if hd&1 != 0 {
		goto a5
	}
a6:
	c4 = 4
	c5 = cD - c4
	if c5 != 0 {
		a5 = a5 + c4
		cD = c5
		goto a4
	}
	N = l0
	O = t
i:
	hS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	hT = Fn965(m, hS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6431(m, d)
	a = m.M
	b = m.StepsLeft
	bg = N
	bh = O
t:
	c = bg
	j = bh
	goto I
aW:
	gx = m.G0
	h = gx - 1072
	m.G0 = h
	m.StepsLeft = b - 1
	a0 = Fn926(m, 8550210)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto l
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if gy == 0 {
		goto l
	}
	cp = h + 48
	m.StepsLeft = b - 1
	gz = Fn914(m, 25349932, cp)
	a = m.M
	b = m.StepsLeft
	gA = *(*int32)(unsafe.Add(a, uint32(h)+56))
	kO = *(*int64)(unsafe.Add(a, uint32(h)+48))
	gB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[63])), base.Ui32(int32(1))))
	gC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(h+36))) = gB
	*(*int32)(unsafe.Add(a, uint32(h+32))) = gC
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a0
	gD = base.I32_div_s(gA, int32(1000))
	gr = 1000000
	kP = base.I64_div_s(base.I64_extend_i32_s(gD)+kO*gr, gr)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = kP
	cq = 1024
	m.StepsLeft = b - 1
	gE = Fn991(m, cp, cq, 8469032, h+16)
	a = m.M
	b = m.StepsLeft
	if uint32(cq) <= uint32(gE) {
		goto a7
	}
	m.StepsLeft = b - 1
	cr = Fn972(m, h+48, 8402712)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cr
	if cr != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 48
	gI = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn973(m, gI, 8636937, h)
	a = m.M
	b = m.StepsLeft
a9:
	gJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(gJ)
l:
	m.G0 = h + 1072
	gK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gK == 0 {
		bg = l0
		bh = t
		goto t
	}
	goto aX
a7:
	gF = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	gG = Fn985(m, 8635206, 56, 1, gF)
	a = m.M
	b = m.StepsLeft
	goto l
a8:
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(gH)
	goto a9
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 42
	m.StepsLeft = b - 1
	Fn6431(m, d)
	a = m.M
	b = m.StepsLeft
	gM = m.G0
	i = gM - 1072
	m.G0 = i
	m.StepsLeft = b - 1
	a1 = Fn926(m, 8550210)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		goto m
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if gN == 0 {
		goto m
	}
	cs = i + 48
	m.StepsLeft = b - 1
	gO = Fn914(m, 25349932, cs)
	a = m.M
	b = m.StepsLeft
	gP = *(*int32)(unsafe.Add(a, uint32(i)+56))
	kQ = *(*int64)(unsafe.Add(a, uint32(i)+48))
	gQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[63])), base.Ui32(int32(1))))
	gR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(i+36))) = gQ
	*(*int32)(unsafe.Add(a, uint32(i+32))) = gR
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a1
	gS = base.I32_div_s(gP, int32(1000))
	gs = 1000000
	kR = base.I64_div_s(base.I64_extend_i32_s(gS)+kQ*gs, gs)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = kR
	ct = 1024
	m.StepsLeft = b - 1
	gT = Fn991(m, cs, ct, 8469032, i+16)
	a = m.M
	b = m.StepsLeft
	if uint32(ct) <= uint32(gT) {
		goto ba
	}
	m.StepsLeft = b - 1
	cu = Fn972(m, i+48, 8402712)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cu
	if cu != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 48
	gX = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn973(m, gX, 8636937, i)
	a = m.M
	b = m.StepsLeft
bc:
	gY = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(gY)
m:
	m.G0 = i + 1072
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gZ == 0 {
		bg = l0
		bh = t
		goto t
	}
	goto aZ
ba:
	gU = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	gV = Fn985(m, 8635206, 56, 1, gU)
	a = m.M
	b = m.StepsLeft
	goto m
bb:
	gW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(gW)
	goto bc
a1:
	cx = 4
	cy = cw - cx
	if cy != 0 {
		a2 = a2 + cx
		cw = cy
		goto a0
	}
	N = l0
	O = t
	goto i
a2:
	cz = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if cz != a3 {
		goto bd
	}
	a4 = cz
be:
	g8 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(l)+72))
	ha = *(*int32)(unsafe.Add(a, uint32(d)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	m.StepsLeft = b - 1
	m.T0[hb].(func(*base.Module, int32, int32, int32))(m, d, a4+8, g8-g9)
	a = m.M
	b = m.StepsLeft
	goto a3
bd:
	ap = a3
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(d)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.StepsLeft = b - 1
	m.T0[g7].(func(*base.Module, int32, int32, int32))(m, d, ap+8, g5)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(ap)))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if cA != cB {
		ap = cA
		goto bf
	}
	a4 = cB
	goto be
a5:
	he = m.G0
	g = he - 128
	m.G0 = g
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+132)))
	if hf&2 != 0 {
		goto bg
	}
	hi = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = hi
	m.StepsLeft = b - 1
	Fn5445(m, d, 8630839, g+112)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a6 != 0 {
		goto bh
	}
bi:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if a8 != 0 {
		goto bj
	}
bk:
	hx = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = hx
	m.StepsLeft = b - 1
	Fn5445(m, d, 8630049, g+96)
	a = m.M
	b = m.StepsLeft
	hy = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = hy
	m.StepsLeft = b - 1
	Fn5445(m, d, 8630023, g+80)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if ba != 0 {
		goto bl
	}
bm:
	hG = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = hG
	m.StepsLeft = b - 1
	Fn5445(m, d, 8630040, g - -64)
	a = m.M
	b = m.StepsLeft
	hH = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = hH
	m.StepsLeft = b - 1
	Fn5445(m, d, 8630014, g+48)
	a = m.M
	b = m.StepsLeft
	hI = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if hI == 0 {
		goto u
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if cN == 0 {
		goto u
	}
	F = 1
	G = cN
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if hJ == 0 {
		x = G
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+104))
	cO = -2
	cP = F * -1640531527
	if uint32(cP) <= 1 {
		goto bo
	}
	at = cP & cO
bp:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	au = int32(uint32(at) >> (uint(cQ) % 32))
	bc = *(*int32)(unsafe.Add(a, uint32(L+au<<2)))
	if bc == 0 {
		x = G
		goto g
	}
	cR = 32 - cQ
	if L != 0 {
		goto bq
	}
	cS = 0
br:
	bd = L + cS<<2
	if at == bc&-2 {
		goto bs
	}
bt:
	cT = -1
	cU = int32(int64(cT<<(uint(cR)%32)) ^ int64(cT))
	cV = cU & (au + 1)
	cW = *(*int32)(unsafe.Add(a, uint32(L+cV<<2)))
	if cW == 0 {
		x = G
		goto g
	}
	av = cV
	be = 2
	bf = cW
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == bf&-2 {
		goto bv
	}
bw:
	cX = (av + be) & cU
	cY = *(*int32)(unsafe.Add(a, uint32(L+cX<<2)))
	if cY != 0 {
		av = cX
		be = be + 1
		bf = cY
		goto bu
	}
	x = G
g:
	c1 = F + 1
	if uint32(c1) <= uint32(x) {
		F = c1
		G = x
		goto bn
	}
u:
	hN = *(*int32)(unsafe.Add(a, uint32(e)+120))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = hN
	m.StepsLeft = b - 1
	Fn5445(m, d, 8630058, g+16)
	a = m.M
	b = m.StepsLeft
	hO = *(*int32)(unsafe.Add(a, uint32(e)+124))
	*(*int32)(unsafe.Add(a, uint32(g))) = hO
	m.StepsLeft = b - 1
	Fn5445(m, d, 8630032, g)
	a = m.M
	b = m.StepsLeft
	hP = *(*int32)(unsafe.Add(a, uint32(d)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	m.StepsLeft = b - 1
	m.T0[hQ].(func(*base.Module, int32, int32, int32))(m, d, 8631301, 14)
	a = m.M
	b = m.StepsLeft
bx:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ao
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = ao
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = y
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if c2 == y {
		goto v
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	c3 = int32(4) << (uint(32-hR) % 32)
	if c3 == 0 {
		goto v
	}
	base.MemoryFill(m, c2, int32(0), c3)
v:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 0
	gt = 0
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = gt
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = gt
	m.G0 = g + 128
	goto a6
bg:
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+44))
	m.StepsLeft = b - 1
	m.T0[hh].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	goto bx
bh:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cE != a6 {
		goto by
	}
	a7 = cE
bz:
	hm = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(d)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	m.StepsLeft = b - 1
	m.T0[hp].(func(*base.Module, int32, int32, int32))(m, d, a7+8, hm-hn)
	a = m.M
	b = m.StepsLeft
	goto bi
by:
	aq = a6
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(d)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.StepsLeft = b - 1
	m.T0[hl].(func(*base.Module, int32, int32, int32))(m, d, aq+8, hj)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(aq)))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cF != cG {
		aq = cF
		goto bA
	}
	a7 = cG
	goto bz
bj:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if cH != a8 {
		goto bB
	}
	a9 = cH
bC:
	ht = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(e)+48))
	hv = *(*int32)(unsafe.Add(a, uint32(d)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	m.StepsLeft = b - 1
	m.T0[hw].(func(*base.Module, int32, int32, int32))(m, d, a9+8, ht-hu)
	a = m.M
	b = m.StepsLeft
	goto bk
bB:
	ar = a8
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(d)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.StepsLeft = b - 1
	m.T0[hs].(func(*base.Module, int32, int32, int32))(m, d, ar+8, hq)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(ar)))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if cI != cJ {
		ar = cI
		goto bD
	}
	a9 = cJ
	goto bC
bl:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if cK != ba {
		goto bE
	}
	bb = cK
bF:
	hC = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(e)+80))
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	m.StepsLeft = b - 1
	m.T0[hF].(func(*base.Module, int32, int32, int32))(m, d, bb+8, hC-hD)
	a = m.M
	b = m.StepsLeft
	goto bm
bE:
	as = ba
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(d)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.StepsLeft = b - 1
	m.T0[hB].(func(*base.Module, int32, int32, int32))(m, d, as+8, hz)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(as)))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if cL != cM {
		as = cL
		goto bG
	}
	bb = cM
	goto bF
bo:
	at = cO
	goto bp
bq:
	cS = int32(1) << (uint(cR) % 32)
	goto br
w:
	if uint32(c0) < 2 {
		x = G
		goto g
	}
	kS = *(*int64)(unsafe.Add(a, uint32(bd+cZ<<4)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = kS
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = F
	m.StepsLeft = b - 1
	Fn5445(m, d, 8630066, g+32)
	a = m.M
	b = m.StepsLeft
	hM = *(*int32)(unsafe.Add(a, uint32(e)+128))
	x = hM
	goto g
bs:
	hK = *(*int32)(unsafe.Add(a, uint32(bd+au<<4)))
	if hK == F {
		cZ = au
		c0 = bc
		goto w
	}
	goto bt
bv:
	hL = *(*int32)(unsafe.Add(a, uint32(bd+av<<4)))
	if hL == F {
		cZ = av
		c0 = bf
		goto w
	}
	goto bw
J:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = hV
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(bi)
	m.StepsLeft = b - 1
	Fn6653(m, j+4)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(c6)+2312))
	*(*int32)(unsafe.Add(a, uint32(c6)+2312)) = hW - bi
	H = *(*int32)(unsafe.Add(a, uint32(c)+864))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+856)))
	if H != 0 {
		goto bH
	}
	c7 = 0
bI:
	bj = c7 << 2
	bk = H + bj
	aw = bk + bj
	if H == 0 {
		goto bJ
	}
	hY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1 < uint32(hY) {
		ax = H
		P = bk
		goto n
	}
	I = H + 4
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = I + bj
	if uint32(aw) <= uint32(bl) {
		ax = I
		P = bl
		goto n
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(hZ) < 2 {
		I = I + 4
		goto bK
	}
	ax = I
	P = bl
n:
	if P != aw {
		goto bL
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+796)) = 0
	goto K
bH:
	c7 = bi << (uint(32-hX) % 32)
	goto bI
bJ:
	ax = 0
	P = bk
	goto n
bL:
	c8 = ax
	bm = P
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(h0)+160)) = 0
	c9 = 4
	Q = bm + c9
	ay = c8 + c9
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aw) <= uint32(Q) {
		goto bP
	}
	da = 4
	h1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(h1) < 2 {
		Q = Q + da
		ay = ay + da
		goto bO
	}
bP:
	if Q != aw {
		c8 = ay
		bm = Q
		goto bN
	}
	goto bM
L:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(dc)+724))
	*(*int32)(unsafe.Add(a, uint32(dc)+724)) = h5 - 1
	goto M
N:
	v = bn
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 25405036
	dg = *(*int32)(unsafe.Add(a, uint32(v+20)))
	if dg != v+32 {
		goto bR
	}
bS:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if h8 != 0 {
		goto x
	}
	R = v + 8
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if R == bo {
		goto x
	}
	bp = v + 12
	h9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = bo
	ia = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = ia
	*(*int32)(unsafe.Add(a, uint32(bp))) = R
	*(*int32)(unsafe.Add(a, uint32(R))) = R
x:
	dh = v + 48
	if uint32(dh) < uint32(bn+df*48) {
		v = dh
		goto bQ
	}
	ib = *(*int32)(unsafe.Add(a, uint32(c)+1164))
	bq = ib
	goto O
bR:
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
	goto bS
P:
	m.StepsLeft = b - 1
	Fn1062(m, bq)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	dk = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if dk != 0 {
		goto bT
	}
bU:
	m.StepsLeft = b - 1
	Fn2610(m, k)
	a = m.M
	b = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	if do != 0 {
		goto bV
	}
bW:
	dp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	if dp != 0 {
		goto bX
	}
bY:
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if dq != 0 {
		goto bZ
	}
b0:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto W
bT:
	br = dk
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = *(*int32)(unsafe.Add(a, uint32(k)+80))
	bs = *(*int32)(unsafe.Add(a, uint32(ic+br<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = br - 1
	dl = *(*int32)(unsafe.Add(a, uint32(bs)+104))
	if dl != 0 {
		goto b2
	}
b3:
	dm = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	if dm != 0 {
		goto b4
	}
b5:
	dn = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if dn != 0 {
		br = dn
		goto b1
	}
	goto bU
b2:
	m.StepsLeft = b - 1
	Fn1062(m, dl)
	a = m.M
	b = m.StepsLeft
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn1062(m, dm)
	a = m.M
	b = m.StepsLeft
	goto b5
bV:
	m.StepsLeft = b - 1
	Fn2133(m, do)
	a = m.M
	b = m.StepsLeft
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn2133(m, dp)
	a = m.M
	b = m.StepsLeft
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn2133(m, dq)
	a = m.M
	b = m.StepsLeft
	goto b0
X:
	id = m.G1
	z = bt + 4
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(z)))
	if w == 0 {
		goto a
	}
	az = w & -1048576
	ds = *(*int32)(unsafe.Add(a, uint32(az)))
	if ds == 0 {
		goto b7
	}
	S = ds
b8:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	io = int32(*(*uint8)(unsafe.Add(a, uint32(S)+273)))
	if io != 1 {
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(S)+156))
	if ip == z {
		goto b9
	}
	n = S + 128
	iq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if iq == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dv = -2
	bw = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dw = bw * -480352335
	if uint32(dw) <= 1 {
		goto ca
	}
	aA = dw & dv
cb:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	dy = int32(uint32(aA) >> (uint(dx) % 32))
	dz = dy << 2
	dA = T + dz
	bx = *(*int32)(unsafe.Add(a, uint32(dA)))
	if bx == 0 {
		goto a
	}
	dB = 32 - dx
	if T != 0 {
		goto cc
	}
	dC = 0
cd:
	dD = T + dC<<2
	if aA == bx&-2 {
		goto ce
	}
cf:
	dE = -1
	dF = int32(int64(dE<<(uint(dB)%32)) ^ int64(dE))
	dG = dF & (dy + 1)
	dH = T + dG<<2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI == 0 {
		goto a
	}
	by = 2
	bz = dI
	bA = dG
	dJ = dH
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == bz&-2 {
		goto ch
	}
ci:
	dK = (by + bA) & dF
	dL = T + dK<<2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if dM != 0 {
		by = by + 1
		bz = dM
		bA = dK
		dJ = dL
		goto cg
	}
a:
	if uint32(z+4) < uint32(bt+dr<<3) {
		z = z + 8
		goto b6
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+820))
	bD = iy
	goto Y
b7:
	bu = *(*int32)(unsafe.Add(a, uint32(az)+32))
	ie = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu)+8))))
	if ie == 0 {
		goto a
	}
	ig = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(ig)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		bv = w
		goto y
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+16)))
	if ih == 1 {
		goto cj
	}
ck:
	il = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	in = *(*int32)(unsafe.Add(a, uint32(im<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, il, w, in)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(z)))
	if dt == 0 {
		goto a
	}
	bv = dt
y:
	du = *(*int32)(unsafe.Add(a, uint32(bv&-1048576)))
	if du == 0 {
		goto a
	}
	S = du
	goto b8
cj:
	ii = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+68))
	ik = *(*int32)(unsafe.Add(a, uint32(id+172)))
	if ij != ik {
		bv = w
		goto y
	}
	goto ck
b9:
	*(*int32)(unsafe.Add(a, uint32(S)+156)) = 0
	goto a
ca:
	aA = dv
	goto cb
cc:
	dC = int32(1) << (uint(dB) % 32)
	goto cd
z:
	if uint32(bB) < 2 {
		goto a
	}
	if bB&1 != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
cm:
	iu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dO = 1
	dP = iu - dO
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = dP
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	iw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iw != 0 {
		goto cn
	}
	aB = 0
co:
	if base.B2i32(uint32(aB) < 5)|base.B2i32(uint32(int32(uint32(aB)>>2)) < uint32(dP)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ix = Fn1135(m, n, int32(uint32(aB)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
ce:
	ir = *(*int32)(unsafe.Add(a, uint32(dz+dD)))
	if ir == bw {
		bB = bx
		bC = dA
		goto z
	}
	goto cf
ch:
	is = *(*int32)(unsafe.Add(a, uint32(dD+bA<<2)))
	if is == bw {
		bB = bz
		bC = dJ
		goto z
	}
	goto ci
cl:
	dN = 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dN
	it = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = it + dN
	goto cm
cn:
	aB = dO << (uint(32-iv) % 32)
	goto co
aa:
	m.StepsLeft = b - 1
	iC = Fn6462(m, dQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, iC)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, dR)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+664)))
	dS = int32(1) << (uint(32-iD) % 32)
	aC = bE
	dT = dS
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(iE) < 2 {
		goto b
	}
	bF = aC + dS<<2
	dU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dU == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(dU&-1048576)))
	if U == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bF
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(U)+273)))
	if iF != 1 {
		goto b
	}
	iG = *(*int32)(unsafe.Add(a, uint32(U)+156))
	if iG == bF {
		goto cq
	}
	o = U + 128
	iH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if iH == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dV = -2
	bG = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dW = bG * -480352335
	if uint32(dW) <= 1 {
		goto cr
	}
	aD = dW & dV
cs:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dY = int32(uint32(aD) >> (uint(dX) % 32))
	dZ = dY << 2
	d0 = V + dZ
	bH = *(*int32)(unsafe.Add(a, uint32(d0)))
	if bH == 0 {
		goto b
	}
	d1 = 32 - dX
	if V != 0 {
		goto ct
	}
	d2 = 0
cu:
	d3 = V + d2<<2
	if aD == bH&-2 {
		goto cv
	}
cw:
	d4 = -1
	d5 = int32(int64(d4<<(uint(d1)%32)) ^ int64(d4))
	d6 = d5 & (dY + 1)
	d7 = V + d6<<2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if d8 == 0 {
		goto b
	}
	bI = 2
	bJ = d8
	bK = d6
	d9 = d7
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == bJ&-2 {
		goto cy
	}
cz:
	ea = (bI + bK) & d5
	eb = V + ea<<2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if ec != 0 {
		bI = bI + 1
		bJ = ec
		bK = ea
		d9 = eb
		goto cx
	}
b:
	eg = dT - 1
	if eg != 0 {
		aC = aC + 4
		dT = eg
		goto cp
	}
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	goto af
cq:
	*(*int32)(unsafe.Add(a, uint32(U)+156)) = 0
	goto b
cr:
	aD = dV
	goto cs
ct:
	d2 = int32(1) << (uint(d1) % 32)
	goto cu
A:
	if uint32(bL) < 2 {
		goto b
	}
	if bL&1 != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
cB:
	iL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ee = 1
	ef = iL - ee
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ef
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	iN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iN != 0 {
		goto cC
	}
	aE = 0
cD:
	if base.B2i32(uint32(aE) < 5)|base.B2i32(uint32(int32(uint32(aE)>>2)) < uint32(ef)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	iO = Fn1135(m, o, int32(uint32(aE)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
cv:
	iI = *(*int32)(unsafe.Add(a, uint32(dZ+d3)))
	if iI == bG {
		bL = bH
		bM = d0
		goto A
	}
	goto cw
cy:
	iJ = *(*int32)(unsafe.Add(a, uint32(d3+bK<<2)))
	if iJ == bG {
		bL = bJ
		bM = d9
		goto A
	}
	goto cz
cA:
	ed = 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ed
	iK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = iK + ed
	goto cB
cC:
	aE = ee << (uint(32-iM) % 32)
	goto cD
ag:
	iP = m.G0
	aF = iP - 16
	m.G0 = aF
	W = *(*int32)(unsafe.Add(a, uint32(u)+136))
	if W != 0 {
		goto cE
	}
cF:
	aK = *(*int32)(unsafe.Add(a, uint32(u)+104))
	if aK != 0 {
		goto cG
	}
cH:
	m.StepsLeft = b - 1
	jw = Fn11112(m, u+8, 25404984)
	a = m.M
	b = m.StepsLeft
	m.G0 = aF + 16
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto ah
cE:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+128)))
	aG = int32(1) << (uint(32-iQ) % 32)
	iR = m.G0
	aH = iR - 16
	m.G0 = aH
	if aG != 0 {
		goto cI
	}
cJ:
	if W != 0 {
		goto cK
	}
cL:
	m.G0 = aH + 16
	goto cF
cI:
	iS = m.G1
	bN = W
	eh = aG
	J = W + aG<<2
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(iT) < 2 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if A == 0 {
		goto j
	}
	X = A & -1048576
	iU = *(*int32)(unsafe.Add(a, uint32(X)))
	if iU == 0 {
		goto cN
	}
	iV = *(*int32)(unsafe.Add(a, uint32(A-8)))
	ei = iV & -4
cO:
	iW = *(*int32)(unsafe.Add(a, uint32(ei)))
	iX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iW)+8))))
	if iX == 0 {
		goto j
	}
	iY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(iY)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, uint32(X)+32))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+16)))
	if iZ == 1 {
		goto cP
	}
cQ:
	i3 = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, i3, A, i5)
	a = m.M
	b = m.StepsLeft
j:
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if ek == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ek&-1048576)))
	if Y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = J
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+273)))
	if i6 != 1 {
		goto c
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)+156))
	if i7 == J {
		goto cR
	}
	p = Y + 128
	i8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if i8 == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	el = -2
	bO = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	em = bO * -480352335
	if uint32(em) <= 1 {
		goto cS
	}
	aI = em & el
cT:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	eo = int32(uint32(aI) >> (uint(en) % 32))
	ep = eo << 2
	eq = Z + ep
	bP = *(*int32)(unsafe.Add(a, uint32(eq)))
	if bP == 0 {
		goto c
	}
	er = 32 - en
	if Z != 0 {
		goto cU
	}
	es = 0
cV:
	et = Z + es<<2
	if aI == bP&-2 {
		goto cW
	}
cX:
	eu = -1
	ev = int32(int64(eu<<(uint(er)%32)) ^ int64(eu))
	ew = ev & (eo + 1)
	ex = Z + ew<<2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if ey == 0 {
		goto c
	}
	bQ = 2
	bR = ey
	bS = ew
	ez = ex
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == bR&-2 {
		goto cZ
	}
c0:
	eA = (bQ + bS) & ev
	eB = Z + eA<<2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	if eC != 0 {
		bQ = bQ + 1
		bR = eC
		bS = eA
		ez = eB
		goto cY
	}
c:
	eG = eh - 1
	if eG != 0 {
		bN = bN + 4
		eh = eG
		J = J + 24
		goto cM
	}
	goto cJ
cN:
	ei = X + 32
	goto cO
cP:
	i0 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+68))
	i2 = *(*int32)(unsafe.Add(a, uint32(iS+172)))
	if i1 != i2 {
		goto j
	}
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(Y)+156)) = 0
	goto c
cS:
	aI = el
	goto cT
cU:
	es = int32(1) << (uint(er) % 32)
	goto cV
B:
	if uint32(bT) < 2 {
		goto c
	}
	if bT&1 != 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
c2:
	jc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eE = 1
	eF = jc - eE
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = eF
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	je = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if je != 0 {
		goto c3
	}
	aJ = 0
c4:
	if base.B2i32(uint32(aJ) < 5)|base.B2i32(uint32(int32(uint32(aJ)>>2)) < uint32(eF)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	jf = Fn1135(m, p, int32(uint32(aJ)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
cW:
	i9 = *(*int32)(unsafe.Add(a, uint32(ep+et)))
	if i9 == bO {
		bT = bP
		bU = eq
		goto B
	}
	goto cX
cZ:
	ja = *(*int32)(unsafe.Add(a, uint32(et+bS<<2)))
	if ja == bO {
		bT = bR
		bU = ez
		goto B
	}
	goto c0
c1:
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = eD
	jb = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = jb + eD
	goto c2
c3:
	aJ = eE << (uint(32-jd) % 32)
	goto c4
cK:
	jg = *(*int32)(unsafe.Add(a, uint32(u+120)))
	jh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(jg)+48)), base.Ui32(aG*28)))
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto cL
cG:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(u)+96)))
	eH = 32 - ji
	eI = int32(1) << (uint(eH) % 32)
	bV = aK
	eJ = eI
	aa = eI<<2 + aK + 16
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bV)))
	if uint32(jj) < 2 {
		goto d
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if eK == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(eK&-1048576)))
	if ab == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aa
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+273)))
	if jk != 1 {
		goto d
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ab)+156))
	if jl == aa {
		goto c6
	}
	q = ab + 128
	jm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if jm == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eL = -2
	bW = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	eM = bW * -480352335
	if uint32(eM) <= 1 {
		goto c7
	}
	aL = eM & eL
c8:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	eO = int32(uint32(aL) >> (uint(eN) % 32))
	eP = eO << 2
	eQ = ac + eP
	bX = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if bX == 0 {
		goto d
	}
	eR = 32 - eN
	if ac != 0 {
		goto c9
	}
	eS = 0
da:
	eT = ac + eS<<2
	if aL == bX&-2 {
		goto db
	}
dc:
	eU = -1
	eV = int32(int64(eU<<(uint(eR)%32)) ^ int64(eU))
	eW = eV & (eO + 1)
	eX = ac + eW<<2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	if eY == 0 {
		goto d
	}
	bY = 2
	bZ = eY
	b0 = eW
	eZ = eX
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == bZ&-2 {
		goto de
	}
df:
	e0 = (bY + b0) & eV
	e1 = ac + e0<<2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if e2 != 0 {
		bY = bY + 1
		bZ = e2
		b0 = e0
		eZ = e1
		goto dd
	}
d:
	e6 = eJ - 1
	if e6 != 0 {
		bV = bV + 4
		eJ = e6
		aa = aa + 24
		goto c5
	}
	ju = *(*int32)(unsafe.Add(a, uint32(u)+88))
	jv = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ju)+48)), base.Ui32(int32(28)<<(uint(eH)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	goto cH
c6:
	*(*int32)(unsafe.Add(a, uint32(ab)+156)) = 0
	goto d
c7:
	aL = eL
	goto c8
c9:
	eS = int32(1) << (uint(eR) % 32)
	goto da
C:
	if uint32(b1) < 2 {
		goto d
	}
	if b1&1 != 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
dh:
	jq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e4 = 1
	e5 = jq - e4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e5
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	js = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if js != 0 {
		goto di
	}
	aM = 0
dj:
	if base.B2i32(uint32(aM) < 5)|base.B2i32(uint32(int32(uint32(aM)>>2)) < uint32(e5)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	jt = Fn1135(m, q, int32(uint32(aM)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
db:
	jn = *(*int32)(unsafe.Add(a, uint32(eP+eT)))
	if jn == bW {
		b1 = bX
		b2 = eQ
		goto C
	}
	goto dc
de:
	jo = *(*int32)(unsafe.Add(a, uint32(eT+b0<<2)))
	if jo == bW {
		b1 = bZ
		b2 = eZ
		goto C
	}
	goto df
dg:
	e3 = 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = e3
	jp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = jp + e3
	goto dh
di:
	aM = e4 << (uint(32-jr) % 32)
	goto dj
ai:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+616)))
	e7 = int32(1) << (uint(32-jx) % 32)
	aN = b3
	e8 = e7
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(jy) < 2 {
		goto D
	}
	e9 = aN + e7<<2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb
	if fa == fb {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, fa)
	a = m.M
	b = m.StepsLeft
D:
	fc = e8 - 1
	if fc != 0 {
		aN = aN + 4
		e8 = fc
		goto dk
	}
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	goto aj
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = fd
	ff = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = fe
	if ff != 0 {
		goto dl
	}
	fg = fe
dm:
	if fg == 0 {
		goto dn
	}
do:
	jC = *(*int32)(unsafe.Add(a, uint32(f)+36))
	jD = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = jC + (ae - jD)
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ae)
	a = m.M
	b = m.StepsLeft
	jE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if jE != 0 {
		goto o
	}
	goto ak
dl:
	m.StepsLeft = b - 1
	Fn2133(m, ff)
	a = m.M
	b = m.StepsLeft
	jB = *(*int32)(unsafe.Add(a, uint32(f)))
	fg = jB
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto do
al:
	af = c + 572
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = fh
	fj = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = fi
	if fj != 0 {
		goto dq
	}
	fk = fi
dr:
	if fk == 0 {
		goto ds
	}
dt:
	jH = *(*int32)(unsafe.Add(a, uint32(f)+36))
	jI = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = jH + (ag - jI)
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ag)
	a = m.M
	b = m.StepsLeft
	jJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if jJ != 0 {
		goto dp
	}
	goto am
dq:
	m.StepsLeft = b - 1
	Fn2133(m, fj)
	a = m.M
	b = m.StepsLeft
	jG = *(*int32)(unsafe.Add(a, uint32(af)))
	fk = jG
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	goto dt
an:
	ah = c + 580
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = fl
	fn = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = fm
	if fn != 0 {
		goto dv
	}
	fo = fm
dw:
	if fo == 0 {
		goto dx
	}
dy:
	jM = *(*int32)(unsafe.Add(a, uint32(f)+36))
	jN = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = jM + (ai - jN)
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ai)
	a = m.M
	b = m.StepsLeft
	jO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if jO != 0 {
		goto du
	}
	goto ao
dv:
	m.StepsLeft = b - 1
	Fn2133(m, fn)
	a = m.M
	b = m.StepsLeft
	jL = *(*int32)(unsafe.Add(a, uint32(ah)))
	fo = jL
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto dy
ap:
	if B != 0 {
		goto dz
	}
dA:
	goto aq
dz:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = B + 16
	fp = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	if fp != 0 {
		goto dB
	}
dC:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn2133(m, fp)
	a = m.M
	b = m.StepsLeft
	goto dC
ar:
	if C != 0 {
		goto dD
	}
dE:
	goto as
dD:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = C + 16
	fq = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	if fq != 0 {
		goto dF
	}
dG:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn2133(m, fq)
	a = m.M
	b = m.StepsLeft
	goto dG
at:
	if D != 0 {
		goto dH
	}
dI:
	goto au
dH:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = D + 16
	fr = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	if fr != 0 {
		goto dJ
	}
dK:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn2133(m, fr)
	a = m.M
	b = m.StepsLeft
	goto dK
aw:
	fs = aj + 32
	goto ax
ay:
	jW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+68))
	jY = *(*int32)(unsafe.Add(a, uint32(jP+172)))
	if jX != jY {
		goto h
	}
	goto az
aA:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	j4 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j2)+48)), base.Ui32(int32(8)<<(uint(32-j3)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, fv)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	j5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	m.StepsLeft = b - 1
	j7 = m.T0[j6].(func(*base.Module, int32) int32)(m, aO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	fw = 32 - j8
	fx = int32(1) << (uint(fw) % 32)
	aP = b5
	fy = fx
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(j9) < 2 {
		goto e
	}
	b6 = aP + fx<<2
	fz = *(*int32)(unsafe.Add(a, uint32(b6)))
	if fz == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(fz&-1048576)))
	if ak == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b6
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+273)))
	if ka != 1 {
		goto e
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ak)+156))
	if kb == b6 {
		goto dM
	}
	r = ak + 128
	kc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if kc == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fA = -2
	b7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	fB = b7 * -480352335
	if uint32(fB) <= 1 {
		goto dN
	}
	aQ = fB & fA
dO:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	fD = int32(uint32(aQ) >> (uint(fC) % 32))
	fE = fD << 2
	fF = al + fE
	b8 = *(*int32)(unsafe.Add(a, uint32(fF)))
	if b8 == 0 {
		goto e
	}
	fG = 32 - fC
	if al != 0 {
		goto dP
	}
	fH = 0
dQ:
	fI = al + fH<<2
	if aQ == b8&-2 {
		goto dR
	}
dS:
	fJ = -1
	fK = int32(int64(fJ<<(uint(fG)%32)) ^ int64(fJ))
	fL = fK & (fD + 1)
	fM = al + fL<<2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	if fN == 0 {
		goto e
	}
	b9 = 2
	ca = fN
	cb = fL
	fO = fM
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == ca&-2 {
		goto dU
	}
dV:
	fP = (b9 + cb) & fK
	fQ = al + fP<<2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if fR != 0 {
		b9 = b9 + 1
		ca = fR
		cb = fP
		fO = fQ
		goto dT
	}
e:
	fV = fy - 1
	if fV != 0 {
		aP = aP + 4
		fy = fV
		goto dL
	}
	kk = *(*int32)(unsafe.Add(a, uint32(c)+168))
	kl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(kk)+48)), base.Ui32(int32(8)<<(uint(fw)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, b5)
	a = m.M
	b = m.StepsLeft
	goto aF
dM:
	*(*int32)(unsafe.Add(a, uint32(ak)+156)) = 0
	goto e
dN:
	aQ = fA
	goto dO
dP:
	fH = int32(1) << (uint(fG) % 32)
	goto dQ
E:
	if uint32(cc) < 2 {
		goto e
	}
	if cc&1 != 0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
dX:
	kg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fT = 1
	fU = kg - fT
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = fU
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ki = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ki != 0 {
		goto dY
	}
	aR = 0
dZ:
	if base.B2i32(uint32(aR) < 5)|base.B2i32(uint32(int32(uint32(aR)>>2)) < uint32(fU)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	kj = Fn1135(m, r, int32(uint32(aR)>>1))
	a = m.M
	b = m.StepsLeft
	goto e
dR:
	kd = *(*int32)(unsafe.Add(a, uint32(fE+fI)))
	if kd == b7 {
		cc = b8
		cd = fF
		goto E
	}
	goto dS
dU:
	ke = *(*int32)(unsafe.Add(a, uint32(fI+cb<<2)))
	if ke == b7 {
		cc = ca
		cd = fO
		goto E
	}
	goto dV
dW:
	fS = 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = fS
	kf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = kf + fS
	goto dX
dY:
	aR = fT << (uint(32-kh) % 32)
	goto dZ
aG:
	m.StepsLeft = b - 1
	Fn1062(m, fW)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	fX = 32 - kp
	fY = int32(1) << (uint(fX) % 32)
	K = fY<<2 + aT + 16
	fZ = fY
	cf = aT
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cf)))
	if uint32(kq) < 2 {
		goto F
	}
	cg = *(*int32)(unsafe.Add(a, uint32(K-8)))
	if base.B2i32(cg == K+4)|base.B2i32(cg == 0) != 0 {
		goto F
	}
	kr = *(*int32)(unsafe.Add(a, uint32(K-12)))
	ks = *(*int32)(unsafe.Add(a, uint32(K)))
	kt = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(kr)+48)), base.Ui32(ks<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, cg)
	a = m.M
	b = m.StepsLeft
F:
	f0 = fZ - 1
	if f0 != 0 {
		K = K + 28
		fZ = f0
		cf = cf + 4
		goto d0
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c)+104))
	kv = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ku)+48)), base.Ui32(int32(32)<<(uint(fX)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	kz = *(*int32)(unsafe.Add(a, uint32(aV)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	m.StepsLeft = b - 1
	kB = m.T0[kA].(func(*base.Module, int32) int32)(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aV)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(am)+156)) = 0
	goto f
aN:
	aW = f3
	goto aO
aP:
	ga = int32(1) << (uint(f9) % 32)
	goto aQ
G:
	if uint32(cn) < 2 {
		goto f
	}
	if cn&1 != 0 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
d2:
	kI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gm = 1
	gn = kI - gm
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = gn
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	kK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if kK != 0 {
		goto d3
	}
	aX = 0
d4:
	if base.B2i32(uint32(aX) < 5)|base.B2i32(uint32(int32(uint32(aX)>>2)) < uint32(gn)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	kL = Fn1135(m, s, int32(uint32(aX)>>1))
	a = m.M
	b = m.StepsLeft
	goto f
aR:
	kF = *(*int32)(unsafe.Add(a, uint32(f7+gb)))
	if kF == ci {
		cn = cj
		co = f8
		goto G
	}
	goto aS
aU:
	kG = *(*int32)(unsafe.Add(a, uint32(gb+cm<<2)))
	if kG == ci {
		cn = cl
		co = gh
		goto G
	}
	goto aV
d1:
	gl = 1
	*(*int32)(unsafe.Add(a, uint32(co))) = gl
	kH = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = kH + gl
	goto d2
d3:
	aX = gm << (uint(32-kJ) % 32)
	goto d4
}
func Fn6251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ae, gI, gJ, gK, gL, bi, gM, bj, bk, gN, bl, af, bm, e, d int32
	var gO, gP, ag, bn, bo, bp, G, bq, br, i, bs, j, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, k, bL int32
	var l, bM, bN, ah, bO, bP, bQ, ai, bR, bS, bT, aj, bU, bV, bW, ak int32
	var bX, bY, bZ, b0, b1, b2, b3, n, b4, o, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, p, cn, q, co int32
	var cp, al, cq, cr, cs, am, ct, cu, cv, an, cw, cx, cy, ao, cz, cA int32
	var cB, cC, cD, ap, aq, cE, ar, cF, cG, cH, as, cI, cJ, cK, cL, cM int32
	var cN, r, cO, s, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, at, c4, au, c5, av, c6, c7, t, c8, c9, da, db, dc int32
	var K, L, dd, de, aw, df, ax, dg, N, O, dh, di, ay, dj, az, dk int32
	var P, Q, dl, dm, dn, do, aA, dp, aB, dq, dr, aC, ds, dt, du, dv int32
	var dw, aD, dx, aE, dy, dz, dA, dB, dC, dD, dE, aF, dF, aG, dG, dH int32
	var aH, dI, dJ, dK, dL, dM, aI, dN, aJ, dO, dP, dQ, dR, dS, dT, f int32
	var gQ, gR, aK, dU, dV, dW, gS, gT, H, gU, gV, u, dX, I, gW, dY int32
	var dZ, gX, gY, gZ, g0, g1, g2, aL, R, c, d0, g3, g4, aM, d1, d2 int32
	var d3, J, d4, d5, d6, d7, d8, d9, ea, eb, aN, aO, aP, ec, ed, ee int32
	var ef, aQ, eg, eh, ei, ej, ek, el, v, em, w, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, aR, eC, x, eD, y, eE int32
	var eF, aS, eG, eH, eI, aT, eJ, eK, eL, aU, eM, eN, eO, aV, eP, eQ int32
	var eR, eS, eT, z, eU, A, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, B, fb, C, fc, fd, aW, fe, ff, fg, aX int32
	var fh, fi, fj, aY, fk, fl, fm, aZ, fn, fo, fp, fq, fr, D, fs, E int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, a0, a1, fK, fL, F, fM, fN, fO, fP, fQ, S, T, fR, fS, a2 int32
	var fT, a3, fU, U, V, fV, fW, a4, fX, a5, fY, W, X, fZ, f0, g int32
	var f1, f2, a6, a7, f3, f4, f5, a8, f6, f7, f8, f9, ga, a9, ba, gb int32
	var gc, gd, ge, gf, gg, gh, gi, bb, bc, gj, gk, gl, bd, gm, gn, gp int32
	var gq, gr, be, bf, gs, gt, gu, gv, gw, gx int32
	var bg, bh, gy, gz, gA, gB int64
	var Y, gC, gD, Z, gE, aa, gF, gG, ab, gH float64
	var ac, ad float32
	h = 1
	if l2 == 0 {
		g = h
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if bg&-4294967296 != -498216206336 {
		goto n
	}
	ae = l1 + 16
	bh = *(*int64)(unsafe.Add(a, uint32(ae)))
	if bh&-4294967296 != -498216206336 {
		goto n
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gI-16))))
	if gJ&8 == 0 {
		goto o
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK-16))))
	if gL&8 == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bg)+16)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if gM != 0 {
		goto y
	}
	bj = 24
z:
	bk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bh)+16)))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if gN != 0 {
		goto A
	}
	bl = 24
B:
	if bi+bj != bk+bl {
		af = ae
		goto e
	}
p:
	gA = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if gA&-4294967296 != -523986010112 {
		goto C
	}
	dT = 0
D:
	f = dT + l3
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	aK = *(*int32)(unsafe.Add(a, uint32(gR)))
	dU = 25494368
	if uint32(aK) < uint32(dU) {
		goto E
	}
	dV = dU
F:
	if uint32(aK) < 25494080 {
		goto G
	}
	dW = dV
H:
	gS = base.I32_div_s(aK-dW, int32(24))
	switch gS {
	case 0:
		H = 1
		goto d
	case 1, 8:
		goto I
	case 2, 3, 11:
		goto J
	case 4, 5, 6:
		goto K
	case 7, 9, 10, 13:
		goto L
	default:
	case 14:
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
q:
	be = gq
	bf = gr
	gs = d5
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = 255
	gu = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(gt) <= uint32(gu) {
		goto O
	}
	gv = gu
P:
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(gv)
	gw = 1
	gx = gs - gw
	if gx != 0 {
		be = be + 4
		bf = bf + gw
		gs = gx
		goto N
	}
	goto a
r:
	bb = gh
	bc = gi
	gj = d7
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bb)))
	gl = 0
	if gl < gk {
		goto R
	}
	bd = gl
S:
	if 255 <= bd {
		goto T
	}
	gm = bd
U:
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(gm)
	gn = 1
	gp = gj - gn
	if gp != 0 {
		bb = bb + 4
		bc = bc + gn
		gj = gp
		goto Q
	}
	goto a
s:
	a9 = f9
	ba = ga
	gb = d9
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = 255
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if uint32(gc) <= uint32(gd) {
		goto W
	}
	ge = gd
X:
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(ge)
	gf = 1
	gg = gb - gf
	if gg != 0 {
		a9 = a9 + 2
		ba = ba + gf
		gb = gg
		goto V
	}
	goto a
t:
	a6 = f1
	a7 = f2
	f3 = eb
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = int32(*(*int16)(unsafe.Add(a, uint32(a6))))
	f5 = 0
	if f5 < f4 {
		goto Z
	}
	a8 = f5
aa:
	if 255 <= a8 {
		goto ab
	}
	f6 = a8
ac:
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(f6)
	f7 = 1
	f8 = f3 - f7
	if f8 != 0 {
		a6 = a6 + 2
		a7 = a7 + f7
		f3 = f8
		goto Y
	}
	goto a
b:
	m.StepsLeft = b
	return g
e:
	gy = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if gy&-4294967296 != -523986010112 {
		goto ad
	}
	bm = 0
ae:
	e = bm + l3
	gz = *(*int64)(unsafe.Add(a, uint32(af)+24))
	if gz&-4294967296 != -523986010112 {
		goto af
	}
	d = 0
ag:
	gO = *(*int32)(unsafe.Add(a, uint32(l1)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	ag = *(*int32)(unsafe.Add(a, uint32(gP)))
	bn = 25494368
	if uint32(ag) < uint32(bn) {
		goto ah
	}
	bo = bn
ai:
	if uint32(ag) < 25494080 {
		goto aj
	}
	bp = bo
ak:
	G = base.I32_div_s(ag-bp, int32(24))
	switch G {
	case 0:
		goto al
	case 1, 8:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	case 5:
		goto aq
	case 6:
		goto ar
	case 7:
		goto as
	default:
	case 11:
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if l0 == l1 {
		goto p
	}
	af = l1 + 16
	goto e
o:
	if base.I32_wrap_i64(bg) == base.I32_wrap_i64(bh) {
		goto p
	}
	af = ae
	goto e
y:
	bj = 96
	goto z
A:
	bl = 96
	goto B
ad:
	bm = base.I32_wrap_i64(gy)
	goto ae
af:
	d = base.I32_wrap_i64(gz)
	goto ag
u:
	aI = dL
	dN = br
	aJ = dM
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = 255
	dP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(dO) <= uint32(dP) {
		goto av
	}
	dQ = dP
aw:
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(dQ)
	dR = 1
	dS = dN - dR
	if dS != 0 {
		aI = aI + dR
		dN = dS
		aJ = aJ + 4
		goto au
	}
	g = h
	goto b
v:
	aF = dD
	dF = bK
	aG = dE
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aG)))
	dH = 0
	if dH < dG {
		goto ay
	}
	aH = dH
az:
	if 255 <= aH {
		goto aA
	}
	dI = aH
aB:
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(dI)
	dJ = 1
	dK = dF - dJ
	if dK != 0 {
		aF = aF + dJ
		dF = dK
		aG = aG + 4
		goto ax
	}
	g = h
	goto b
w:
	aD = dv
	dx = b3
	aE = dw
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = 255
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if uint32(dy) <= uint32(dz) {
		goto aD
	}
	dA = dz
aE:
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(dA)
	dB = 1
	dC = dx - dB
	if dC != 0 {
		aD = aD + dB
		dx = dC
		aE = aE + 2
		goto aC
	}
	g = h
	goto b
x:
	aA = dn
	dp = cm
	aB = do
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int32(*(*int16)(unsafe.Add(a, uint32(aB))))
	dr = 0
	if dr < dq {
		goto aG
	}
	aC = dr
aH:
	if 255 <= aC {
		goto aI
	}
	ds = aC
aJ:
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ds)
	dt = 1
	du = dp - dt
	if du != 0 {
		aA = aA + dt
		dp = du
		aB = aB + 2
		goto aF
	}
	g = h
	goto b
as:
	ay = e
	dj = l2
	az = d
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = 0
	Z = *(*float64)(unsafe.Add(a, uint32(az)))
	if base.F64_gt(Z, float64(0)) == dk {
		Q = dk
		goto f
	}
	if base.F64_ge(Z, float64(255)) != 0 {
		Q = 255
		goto f
	}
	P = base.I32_trunc_sat_f64_u(Z)
	gE = base.F64_sub(Z, base.F64_convert_i32_u(P))
	if base.F64_eq(gE, float64(0.5)) != 0 {
		goto aL
	}
	Q = base.F64_gt(gE, float64(0.5)) + P
f:
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(Q)
	dm = dj - dl
	if dm != 0 {
		ay = ay + dl
		dj = dm
		az = az + 8
		goto aK
	}
	goto c
ar:
	aw = e
	df = l2
	ax = d
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = 0
	ac = *(*float32)(unsafe.Add(a, uint32(ax)))
	if base.F32_gt(ac, float32(0)) == dg {
		O = dg
		goto g
	}
	if base.F32_ge(ac, float32(255)) != 0 {
		O = 255
		goto g
	}
	N = base.I32_trunc_sat_f32_u(ac)
	gD = base.F64_sub(base.F64_promote_f32(ac), base.F64_convert_i32_u(N))
	if base.F64_eq(gD, float64(0.5)) != 0 {
		goto aN
	}
	O = base.F64_gt(gD, float64(0.5)) + N
g:
	dh = 1
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(O)
	di = df - dh
	if di != 0 {
		aw = aw + dh
		df = di
		ax = ax + 4
		goto aM
	}
	goto c
at:
	au = e
	c5 = l2
	av = d
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	c7 = c6 << 16 & -2147483648
	t = c6 & 32767
	if t != 0 {
		goto aP
	}
	dc = c7
aQ:
	Y = base.F64_reinterpret_i64(base.I64_extend_i32_u(dc) << 32)
	if base.F64_gt(Y, float64(0)) == 0 {
		L = 0
		goto h
	}
	if base.F64_ge(Y, float64(255)) != 0 {
		L = 255
		goto h
	}
	K = base.I32_trunc_sat_f64_u(Y)
	gC = base.F64_sub(Y, base.F64_convert_i32_u(K))
	if base.F64_eq(gC, float64(0.5)) != 0 {
		goto aR
	}
	L = base.F64_gt(gC, float64(0.5)) + K
h:
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(L)
	de = c5 - dd
	if de != 0 {
		au = au + dd
		c5 = de
		av = av + 2
		goto aO
	}
	goto c
am:
	if l2 == 0 {
		g = h
		goto b
	}
	base.MemoryCopy(m, e, d, l2)
	goto c
al:
	ap = (l2 - G) & 3
	if ap == 0 {
		goto aS
	}
	aq = e
	cE = ap
	ar = d
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	cG = 0
	if cG < cF {
		goto aU
	}
	cH = cG
aV:
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(cH)
	as = 1
	cI = ar + as
	cJ = aq + as
	cK = cE - as
	if cK != 0 {
		aq = cJ
		cE = cK
		ar = cI
		goto aT
	}
	cL = cJ
	cM = cI
	cN = ap + G
aW:
	if 4294967292 < uint32(G-l2) {
		g = h
		goto b
	}
	r = cL
	cO = l2 - cN
	s = cM
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	cQ = 0
	if cQ < cP {
		goto aY
	}
	cR = cQ
aZ:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cR)
	cS = 1
	cT = int32(*(*int8)(unsafe.Add(a, uint32(s+cS))))
	cU = 0
	if cU < cT {
		goto a0
	}
	cV = cU
a1:
	*(*uint8)(unsafe.Add(a, uint32(r+cS))) = uint8(cV)
	cW = 2
	cX = int32(*(*int8)(unsafe.Add(a, uint32(s+cW))))
	cY = 0
	if cY < cX {
		goto a2
	}
	cZ = cY
a3:
	*(*uint8)(unsafe.Add(a, uint32(r+cW))) = uint8(cZ)
	c0 = 3
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(s+c0))))
	c2 = 0
	if c2 < c1 {
		goto a4
	}
	c3 = c2
a5:
	*(*uint8)(unsafe.Add(a, uint32(r+c0))) = uint8(c3)
	at = 4
	c4 = cO - at
	if c4 != 0 {
		r = r + at
		cO = c4
		s = s + at
		goto aX
	}
	g = h
	goto b
an:
	cl = 3
	cm = l2 & cl
	if uint32(l2-1) < uint32(cl) {
		dn = e
		do = d
		goto x
	}
	p = e
	cn = l2 & -4
	q = d
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(*(*int16)(unsafe.Add(a, uint32(q))))
	cp = 0
	if cp < co {
		goto a7
	}
	al = cp
a8:
	if 255 <= al {
		goto a9
	}
	cq = al
ba:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cq)
	cr = int32(*(*int16)(unsafe.Add(a, uint32(q+2))))
	cs = 0
	if cs < cr {
		goto bb
	}
	am = cs
bc:
	if 255 <= am {
		goto bd
	}
	ct = am
be:
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(ct)
	cu = int32(*(*int16)(unsafe.Add(a, uint32(q+4))))
	cv = 0
	if cv < cu {
		goto bf
	}
	an = cv
bg:
	if 255 <= an {
		goto bh
	}
	cw = an
bi:
	*(*uint8)(unsafe.Add(a, uint32(p+2))) = uint8(cw)
	cx = int32(*(*int16)(unsafe.Add(a, uint32(q+6))))
	cy = 0
	if cy < cx {
		goto bj
	}
	ao = cy
bk:
	if 255 <= ao {
		goto bl
	}
	cz = ao
bm:
	*(*uint8)(unsafe.Add(a, uint32(p+3))) = uint8(cz)
	cA = 4
	cB = p + cA
	cC = q + 8
	cD = cn - cA
	if cD != 0 {
		p = cB
		cn = cD
		q = cC
		goto a6
	}
	if cm != 0 {
		dn = cB
		do = cC
		goto x
	}
	goto c
ao:
	b2 = 3
	b3 = l2 & b2
	if uint32(l2-1) < uint32(b2) {
		dv = e
		dw = d
		goto w
	}
	n = e
	b4 = l2 & -4
	o = d
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = 255
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(b5) <= uint32(b6) {
		goto bo
	}
	b7 = b6
bp:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b7)
	b8 = 255
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if uint32(b8) <= uint32(b9) {
		goto bq
	}
	ca = b9
br:
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(ca)
	cb = 255
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(o+4))))
	if uint32(cb) <= uint32(cc) {
		goto bs
	}
	cd = cc
bt:
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(cd)
	ce = 255
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(o+6))))
	if uint32(ce) <= uint32(cf) {
		goto bu
	}
	cg = cf
bv:
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(cg)
	ch = 4
	ci = n + ch
	cj = o + 8
	ck = b4 - ch
	if ck != 0 {
		n = ci
		b4 = ck
		o = cj
		goto bn
	}
	if b3 != 0 {
		dv = ci
		dw = cj
		goto w
	}
	goto c
ap:
	bJ = 3
	bK = l2 & bJ
	if uint32(l2-1) < uint32(bJ) {
		dD = e
		dE = d
		goto v
	}
	k = e
	bL = l2 & -4
	l = d
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	bN = 0
	if bN < bM {
		goto bx
	}
	ah = bN
by:
	if 255 <= ah {
		goto bz
	}
	bO = ah
bA:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bQ = 0
	if bQ < bP {
		goto bB
	}
	ai = bQ
bC:
	if 255 <= ai {
		goto bD
	}
	bR = ai
bE:
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bT = 0
	if bT < bS {
		goto bF
	}
	aj = bT
bG:
	if 255 <= aj {
		goto bH
	}
	bU = aj
bI:
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bW = 0
	if bW < bV {
		goto bJ
	}
	ak = bW
bK:
	if 255 <= ak {
		goto bL
	}
	bX = ak
bM:
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(bX)
	bY = 4
	bZ = k + bY
	b0 = l + 16
	b1 = bL - bY
	if b1 != 0 {
		k = bZ
		bL = b1
		l = b0
		goto bw
	}
	if bK != 0 {
		dD = bZ
		dE = b0
		goto v
	}
	goto c
aq:
	bq = 3
	br = l2 & bq
	if uint32(l2-1) < uint32(bq) {
		dL = e
		dM = d
		goto u
	}
	i = e
	bs = l2 & -4
	j = d
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 255
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bt) <= uint32(bu) {
		goto bO
	}
	bv = bu
bP:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bv)
	bw = 255
	bx = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if uint32(bw) <= uint32(bx) {
		goto bQ
	}
	by = bx
bR:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(by)
	bz = 255
	bA = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if uint32(bz) <= uint32(bA) {
		goto bS
	}
	bB = bA
bT:
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(bB)
	bC = 255
	bD = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if uint32(bC) <= uint32(bD) {
		goto bU
	}
	bE = bD
bV:
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(bE)
	bF = 4
	bG = i + bF
	bH = j + 16
	bI = bs - bF
	if bI != 0 {
		i = bG
		bs = bI
		j = bH
		goto bN
	}
	if br != 0 {
		dL = bG
		dM = bH
		goto u
	}
	goto c
ah:
	bo = 25494080
	goto ai
aj:
	bp = 25493792
	goto ak
bO:
	bv = bt
	goto bP
bQ:
	by = bw
	goto bR
bS:
	bB = bz
	goto bT
bU:
	bE = bC
	goto bV
bx:
	ah = bM
	goto by
bz:
	bO = 255
	goto bA
bB:
	ai = bP
	goto bC
bD:
	bR = 255
	goto bE
bF:
	aj = bS
	goto bG
bH:
	bU = 255
	goto bI
bJ:
	ak = bV
	goto bK
bL:
	bX = 255
	goto bM
bo:
	b7 = b5
	goto bp
bq:
	ca = b8
	goto br
bs:
	cd = cb
	goto bt
bu:
	cg = ce
	goto bv
a7:
	al = co
	goto a8
a9:
	cq = 255
	goto ba
bb:
	am = cr
	goto bc
bd:
	ct = 255
	goto be
bf:
	an = cu
	goto bg
bh:
	cw = 255
	goto bi
bj:
	ao = cx
	goto bk
bl:
	cz = 255
	goto bm
aS:
	cL = e
	cM = d
	cN = G
	goto aW
aU:
	cH = cF
	goto aV
aY:
	cR = cP
	goto aZ
a0:
	cV = cT
	goto a1
a2:
	cZ = cX
	goto a3
a4:
	c3 = c1
	goto a5
aP:
	c8 = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(t)))%32)) | int64(c7))
	if uint32(t) <= 1023 {
		goto bW
	}
	da = t
	db = c8
bX:
	dc = db + da<<10
	goto aQ
bW:
	c9 = base.I32_clz(t) - 21
	da = t << (uint(c9) % 32)
	db = c8 - c9<<20
	goto bX
aR:
	L = K&1 + K
	goto h
aN:
	O = N&1 + N
	goto g
aL:
	Q = P&1 + P
	goto f
aG:
	aC = dq
	goto aH
aI:
	ds = 255
	goto aJ
aD:
	dA = dy
	goto aE
ay:
	aH = dG
	goto az
aA:
	dI = 255
	goto aB
av:
	dQ = dO
	goto aw
C:
	dT = base.I32_wrap_i64(gA)
	goto D
d:
	gU = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU&-1048576)+32))
	u = l2 * H
	m.StepsLeft = b - 1
	dX = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		goto bY
	}
	c = dX
bZ:
	if u != 0 {
		goto b0
	}
b1:
	g3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	aM = *(*int32)(unsafe.Add(a, uint32(g4)))
	d1 = 25494368
	if uint32(aM) < uint32(d1) {
		goto b2
	}
	d2 = d1
b3:
	if uint32(aM) < 25494080 {
		goto b4
	}
	d3 = d2
b5:
	J = base.I32_div_s(aM-d3, int32(24))
	switch J {
	case 0:
		goto b6
	case 1, 8:
		goto a
	case 2:
		goto b7
	case 3:
		goto b8
	case 4:
		goto b9
	case 5:
		goto ca
	case 6:
		goto cb
	case 7:
		goto cc
	default:
	case 11:
		goto cd
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
J:
	H = 2
	goto d
M:
	H = 16
	goto d
L:
	H = 8
	goto d
K:
	H = 4
	goto d
I:
	if l2 != 0 {
		goto ce
	}
cf:
	goto c
E:
	dV = 25494080
	goto F
G:
	dW = 25493792
	goto H
ce:
	gT = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	base.MemoryCopy(m, f, gT, l2)
	goto cf
bY:
	I = 0
	gW = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(gW+172)))
	dZ = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(dZ)+68))
	if dY != gX {
		aL = I
		goto i
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dY)+112))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+968))
	if gZ != 0 {
		aL = I
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, dZ+832)
	a = m.M
	b = m.StepsLeft
	switch I {
	case 0:
		goto cg
	case 1:
		goto ch
	case 2:
		goto ci
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if R == 0 {
		g = I
		goto b
	}
	c = R
	goto bZ
i:
	R = aL
	goto j
cg:
	m.StepsLeft = b - 1
	g2 = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	aL = g2
	goto i
ci:
	m.StepsLeft = b - 1
	g1 = Fn1064(m, I, u)
	a = m.M
	b = m.StepsLeft
	R = g1
	goto j
ch:
	m.StepsLeft = b - 1
	g0 = Fn1063(m, u, 1)
	a = m.M
	b = m.StepsLeft
	R = g0
	goto j
b0:
	gB = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if gB&-4294967296 != -523986010112 {
		goto cj
	}
	d0 = 0
ck:
	base.MemoryCopy(m, c, d0, u)
	goto b1
cj:
	d0 = base.I32_wrap_i64(gB)
	goto ck
cc:
	a4 = c
	fX = l2
	a5 = f
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = 0
	ab = *(*float64)(unsafe.Add(a, uint32(a4)))
	if base.F64_gt(ab, float64(0)) == fY {
		X = fY
		goto k
	}
	if base.F64_ge(ab, float64(255)) != 0 {
		X = 255
		goto k
	}
	W = base.I32_trunc_sat_f64_u(ab)
	gH = base.F64_sub(ab, base.F64_convert_i32_u(W))
	if base.F64_eq(gH, float64(0.5)) != 0 {
		goto cm
	}
	X = base.F64_gt(gH, float64(0.5)) + W
k:
	fZ = 1
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(X)
	f0 = fX - fZ
	if f0 != 0 {
		a4 = a4 + 8
		fX = f0
		a5 = a5 + fZ
		goto cl
	}
	goto a
cb:
	a2 = c
	fT = l2
	a3 = f
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = 0
	ad = *(*float32)(unsafe.Add(a, uint32(a2)))
	if base.F32_gt(ad, float32(0)) == fU {
		V = fU
		goto l
	}
	if base.F32_ge(ad, float32(255)) != 0 {
		V = 255
		goto l
	}
	U = base.I32_trunc_sat_f32_u(ad)
	gG = base.F64_sub(base.F64_promote_f32(ad), base.F64_convert_i32_u(U))
	if base.F64_eq(gG, float64(0.5)) != 0 {
		goto co
	}
	V = base.F64_gt(gG, float64(0.5)) + U
l:
	fV = 1
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(V)
	fW = fT - fV
	if fW != 0 {
		a2 = a2 + 4
		fT = fW
		a3 = a3 + fV
		goto cn
	}
	goto a
cd:
	fJ = l2
	a0 = f
	a1 = c
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	fL = fK << 16 & -2147483648
	F = fK & 32767
	if F != 0 {
		goto cq
	}
	fQ = fL
cr:
	aa = base.F64_reinterpret_i64(base.I64_extend_i32_u(fQ) << 32)
	if base.F64_gt(aa, float64(0)) == 0 {
		T = 0
		goto m
	}
	if base.F64_ge(aa, float64(255)) != 0 {
		T = 255
		goto m
	}
	S = base.I32_trunc_sat_f64_u(aa)
	gF = base.F64_sub(aa, base.F64_convert_i32_u(S))
	if base.F64_eq(gF, float64(0.5)) != 0 {
		goto cs
	}
	T = base.F64_gt(gF, float64(0.5)) + S
m:
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(T)
	fS = fJ - fR
	if fS != 0 {
		fJ = fS
		a0 = a0 + fR
		a1 = a1 + 2
		goto cp
	}
	goto a
ct:
	D = c
	fs = l2 & -4
	E = f
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = 255
	fu = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(ft) <= uint32(fu) {
		goto cv
	}
	fv = fu
cw:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(fv)
	fw = 255
	fx = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if uint32(fw) <= uint32(fx) {
		goto cx
	}
	fy = fx
cy:
	*(*uint8)(unsafe.Add(a, uint32(E+1))) = uint8(fy)
	fz = 255
	fA = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if uint32(fz) <= uint32(fA) {
		goto cz
	}
	fB = fA
cA:
	*(*uint8)(unsafe.Add(a, uint32(E+2))) = uint8(fB)
	fC = 255
	fD = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if uint32(fC) <= uint32(fD) {
		goto cB
	}
	fE = fD
cC:
	*(*uint8)(unsafe.Add(a, uint32(E+3))) = uint8(fE)
	fF = 4
	fG = E + fF
	fH = D + 16
	fI = fs - fF
	if fI != 0 {
		D = fH
		fs = fI
		E = fG
		goto cu
	}
	if d5 != 0 {
		gq = fH
		gr = fG
		goto q
	}
	goto a
cD:
	B = c
	fb = l2 & -4
	C = f
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(B)))
	fd = 0
	if fd < fc {
		goto cF
	}
	aW = fd
cG:
	if 255 <= aW {
		goto cH
	}
	fe = aW
cI:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(B+4)))
	fg = 0
	if fg < ff {
		goto cJ
	}
	aX = fg
cK:
	if 255 <= aX {
		goto cL
	}
	fh = aX
cM:
	*(*uint8)(unsafe.Add(a, uint32(C+1))) = uint8(fh)
	fi = *(*int32)(unsafe.Add(a, uint32(B+8)))
	fj = 0
	if fj < fi {
		goto cN
	}
	aY = fj
cO:
	if 255 <= aY {
		goto cP
	}
	fk = aY
cQ:
	*(*uint8)(unsafe.Add(a, uint32(C+2))) = uint8(fk)
	fl = *(*int32)(unsafe.Add(a, uint32(B+12)))
	fm = 0
	if fm < fl {
		goto cR
	}
	aZ = fm
cS:
	if 255 <= aZ {
		goto cT
	}
	fn = aZ
cU:
	*(*uint8)(unsafe.Add(a, uint32(C+3))) = uint8(fn)
	fo = 4
	fp = C + fo
	fq = B + 16
	fr = fb - fo
	if fr != 0 {
		B = fq
		fb = fr
		C = fp
		goto cE
	}
	if d7 != 0 {
		gh = fq
		gi = fp
		goto r
	}
	goto a
cV:
	z = c
	eU = l2 & -4
	A = f
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = 255
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if uint32(eV) <= uint32(eW) {
		goto cX
	}
	eX = eW
cY:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(eX)
	eY = 255
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(z+2))))
	if uint32(eY) <= uint32(eZ) {
		goto cZ
	}
	e0 = eZ
c0:
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(e0)
	e1 = 255
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(z+4))))
	if uint32(e1) <= uint32(e2) {
		goto c1
	}
	e3 = e2
c2:
	*(*uint8)(unsafe.Add(a, uint32(A+2))) = uint8(e3)
	e4 = 255
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(z+6))))
	if uint32(e4) <= uint32(e5) {
		goto c3
	}
	e6 = e5
c4:
	*(*uint8)(unsafe.Add(a, uint32(A+3))) = uint8(e6)
	e7 = 4
	e8 = A + e7
	e9 = z + 8
	fa = eU - e7
	if fa != 0 {
		z = e9
		eU = fa
		A = e8
		goto cW
	}
	if d9 != 0 {
		f9 = e9
		ga = e8
		goto s
	}
	goto a
c5:
	x = c
	eD = l2 & -4
	y = f
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*int16)(unsafe.Add(a, uint32(x))))
	eF = 0
	if eF < eE {
		goto c7
	}
	aS = eF
c8:
	if 255 <= aS {
		goto c9
	}
	eG = aS
da:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(eG)
	eH = int32(*(*int16)(unsafe.Add(a, uint32(x+2))))
	eI = 0
	if eI < eH {
		goto db
	}
	aT = eI
dc:
	if 255 <= aT {
		goto dd
	}
	eJ = aT
de:
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(eJ)
	eK = int32(*(*int16)(unsafe.Add(a, uint32(x+4))))
	eL = 0
	if eL < eK {
		goto df
	}
	aU = eL
dg:
	if 255 <= aU {
		goto dh
	}
	eM = aU
di:
	*(*uint8)(unsafe.Add(a, uint32(y+2))) = uint8(eM)
	eN = int32(*(*int16)(unsafe.Add(a, uint32(x+6))))
	eO = 0
	if eO < eN {
		goto dj
	}
	aV = eO
dk:
	if 255 <= aV {
		goto dl
	}
	eP = aV
dm:
	*(*uint8)(unsafe.Add(a, uint32(y+3))) = uint8(eP)
	eQ = 4
	eR = y + eQ
	eS = x + 8
	eT = eD - eQ
	if eT != 0 {
		x = eS
		eD = eT
		y = eR
		goto c6
	}
	if eb != 0 {
		f1 = eS
		f2 = eR
		goto t
	}
	goto a
b6:
	aN = (l2 - J) & 3
	if aN == 0 {
		goto dn
	}
	aO = c
	aP = f
	ec = aN
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	ee = 0
	if ee < ed {
		goto dp
	}
	ef = ee
dq:
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(ef)
	aQ = 1
	eg = aO + aQ
	eh = aP + aQ
	ei = ec - aQ
	if ei != 0 {
		aO = eg
		aP = eh
		ec = ei
		goto do
	}
	ej = eg
	ek = eh
	el = J + aN
dr:
	if 4294967292 < uint32(J-l2) {
		goto a
	}
	v = ej
	em = l2 - el
	w = ek
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	eo = 0
	if eo < en {
		goto dt
	}
	ep = eo
du:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ep)
	eq = 1
	er = int32(*(*int8)(unsafe.Add(a, uint32(v+eq))))
	es = 0
	if es < er {
		goto dv
	}
	et = es
dw:
	*(*uint8)(unsafe.Add(a, uint32(w+eq))) = uint8(et)
	eu = 2
	ev = int32(*(*int8)(unsafe.Add(a, uint32(v+eu))))
	ew = 0
	if ew < ev {
		goto dx
	}
	ex = ew
dy:
	*(*uint8)(unsafe.Add(a, uint32(w+eu))) = uint8(ex)
	ey = 3
	ez = int32(*(*int8)(unsafe.Add(a, uint32(v+ey))))
	eA = 0
	if eA < ez {
		goto dz
	}
	eB = eA
dA:
	*(*uint8)(unsafe.Add(a, uint32(w+ey))) = uint8(eB)
	aR = 4
	eC = em - aR
	if eC != 0 {
		v = v + aR
		em = eC
		w = w + aR
		goto ds
	}
	goto a
b7:
	ea = 3
	eb = l2 & ea
	if uint32(ea) <= uint32(l2-1) {
		goto c5
	}
	f1 = c
	f2 = f
	goto t
b8:
	d8 = 3
	d9 = l2 & d8
	if uint32(d8) <= uint32(l2-1) {
		goto cV
	}
	f9 = c
	ga = f
	goto s
b9:
	d6 = 3
	d7 = l2 & d6
	if uint32(d6) <= uint32(l2-1) {
		goto cD
	}
	gh = c
	gi = f
	goto r
ca:
	d4 = 3
	d5 = l2 & d4
	if uint32(d4) <= uint32(l2-1) {
		goto ct
	}
	gq = c
	gr = f
	goto q
b2:
	d2 = 25494080
	goto b3
b4:
	d3 = 25493792
	goto b5
dn:
	ej = c
	ek = f
	el = J
	goto dr
dp:
	ef = ed
	goto dq
dt:
	ep = en
	goto du
dv:
	et = er
	goto dw
dx:
	ex = ev
	goto dy
dz:
	eB = ez
	goto dA
c7:
	aS = eE
	goto c8
c9:
	eG = 255
	goto da
db:
	aT = eH
	goto dc
dd:
	eJ = 255
	goto de
df:
	aU = eK
	goto dg
dh:
	eM = 255
	goto di
dj:
	aV = eN
	goto dk
dl:
	eP = 255
	goto dm
cX:
	eX = eV
	goto cY
cZ:
	e0 = eY
	goto c0
c1:
	e3 = e1
	goto c2
c3:
	e6 = e4
	goto c4
cF:
	aW = fc
	goto cG
cH:
	fe = 255
	goto cI
cJ:
	aX = ff
	goto cK
cL:
	fh = 255
	goto cM
cN:
	aY = fi
	goto cO
cP:
	fk = 255
	goto cQ
cR:
	aZ = fl
	goto cS
cT:
	fn = 255
	goto cU
cv:
	fv = ft
	goto cw
cx:
	fy = fw
	goto cy
cz:
	fB = fz
	goto cA
cB:
	fE = fC
	goto cC
cq:
	fM = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(F)))%32)) | int64(fL))
	if uint32(F) <= 1023 {
		goto dB
	}
	fO = fM
	fP = F
dC:
	fQ = fO + fP<<10
	goto cr
dB:
	fN = base.I32_clz(F) - 21
	fO = fM - fN<<20
	fP = F << (uint(fN) % 32)
	goto dC
cs:
	T = S&1 + S
	goto m
co:
	V = U&1 + U
	goto l
cm:
	X = W&1 + W
	goto k
Z:
	a8 = f4
	goto aa
ab:
	f6 = 255
	goto ac
W:
	ge = gc
	goto X
R:
	bd = gk
	goto S
T:
	gm = 255
	goto U
O:
	gv = gt
	goto P
}
func Fn6610(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, g, d, H, hp, bI, dx, bJ, hq, hr, hs, bK, ht, hu, a1, hv int32
	var hw, dy, hx, hy, ab, bL, hz, hA, dz, hB, o, dA, bM, dB, hC, hD int32
	var hE, bN, dC, bO, hF, hG, hH, bP, hI, hJ, a2, hK, hL, dD, hM, hN int32
	var ac, bQ, hO, hP, dE, hQ, dF, bR, dG, hR, hS, C, hT, hU, a3, dH int32
	var I, f, dI, hV, h, hW, a4, hX, dJ, dK, dL, hY, hZ, h0, bS, h1 int32
	var h2, h3, h4, h5, dM, a5, dN, bT, h6, h7, h8, h9, bU, bV, a6, dO int32
	var ia, bW, ad, dP, ay, p, dQ, ae, dR, ib, ic, dS, bX, bY, bZ, dT int32
	var id, ie, ig, ih, ii, dU, ij, ik, il, im, k, in, dV, io, ip, iq int32
	var dW, ir, is, it, iu, b0, dX, O, dY, P, iv, iw, ix, az, dZ, aA int32
	var a7, iy, b1, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, q, d0, af int32
	var d1, iJ, iK, d2, b2, b3, b4, d3, iL, iM, iN, iO, iP, iQ, d4, iR int32
	var iS, iT, iU, l, iV, d5, iW, iX, iY, d6, iZ, i0, i1, i2, b5, d7 int32
	var Q, d8, R, i3, i4, i5, aB, d9, aC, a8, i6, b6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, r, ea, ag, eb, jh, ji, ec, b7, b8, b9 int32
	var ed, jj, jk, jl, jm, jn, jo, ee, jp, ef, ca, jq, jr, js, jt, eg int32
	var eh, ei, ju, jv, ej, ek, el, jw, jx, em, Y, en, aD, cb, eo, aE int32
	var a9, jy, cc, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, s, ep, ah int32
	var eq, jJ, jK, er, cd, ce, cf, es, jL, jM, jN, jO, jP, ba, et, aF int32
	var eu, aG, bb, jQ, cg, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, t int32
	var ev, ai, ew, j1, j2, ex, ch, ci, cj, ey, j3, j4, j5, j6, j7, j8 int32
	var ez, j9, ka, kb, ck, eA, bc, aH, eB, aI, bd, kc, cl, kd, ke, kf int32
	var kg, kh, ki, kj, kk, kl, km, u, eC, aj, eD, kn, ko, eE, cm, cn int32
	var co, eF, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, be, kz, eG, kA int32
	var kB, bf, kC, kD, eH, cp, cq, eI, cr, kE, kF, kG, cs, kH, kI, bg int32
	var kJ, kK, eJ, kL, bh, kM, eK, kN, kO, n, j, aJ, D, kP, eL, eM int32
	var kQ, eN, kR, kS, kT, ct, cu, eO, cv, kU, kV, kW, cw, kX, kY, bi int32
	var kZ, k0, eP, k1, eQ, k2, eR, J, eS, eT, eU, ak, aK, bj, k3, k4 int32
	var k5, eV, bk, k6, bl, cx, aL, Z, bm, k7, k8, cy, cz, k9, la, bn int32
	var lb, bo, lc, bp, cA, al, bq, ld, cB, cC, eW, eX, cD, eY, eZ, br int32
	var le, lf, lg, lh, li, lj, lk, ll, e0, e1, lm, ln, aM, aN, e2, lo int32
	var lp, c, lq, e3, e4, lr, ls, e5, lt, cE, e6, e7, e8, e9, fa, lu int32
	var lv, lw, lx, fb, ly, fc, fd, lz, lA, lB, lC, fe, ff, lD, lE, lF int32
	var lG, lH, lI, lJ, lK, lL, lM, fg, fh, lN, fi, lO, fj, fk, lP, lQ int32
	var lR, fl, fm, fn, fo, lS, bs, lT, K, cF, fp, fq, lU, F, fr, S int32
	var T, fs, ft, fu, lV, lW, fv, cG, lX, lY, lZ, fw, fx, fy, fz, l2 int32
	var fA, l3, l4, l5, bt, l6, l7, l8, fB, fC, fD, aO, l9, ma, mb, e int32
	var mc, fE, fF, fG, fH, fI, fJ, md, me, mf, mg, fK, fL, mh, mi, mj int32
	var mk, fM, fN, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, fO, mw int32
	var fP, fQ, fR, mx, fS, my, fT, mz, fU, mA, mB, fV, fW, fX, fY, fZ int32
	var mC, f0, bu, mD, L, cH, f1, f2, mE, G, f3, U, V, f4, f5, f6 int32
	var mF, mG, f7, cI, mH, mI, mJ, f8, f9, ga, gb, mK, gc, mL, mM, mN int32
	var bv, mO, mP, mQ, gd, ge, gf, E, mR, mS, mT, mU, aP, gg, gh, aQ int32
	var bw, mV, cJ, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, v, gi, am int32
	var gj, m6, m7, gk, cK, cL, cM, gl, m8, m9, na, nb, nc, aR, gm, aS int32
	var bx, nd, cN, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, w, gn, an int32
	var gp, no, np, gq, cO, cP, cQ, gr, nq, nr, ns, nt, nu, nv, nw, cR int32
	var gs, cS, nx, i, ny, by, nz, gt, gu, gv, nA, nB, nC, cT, nD, nE int32
	var nF, nG, nH, gw, bz, gx, cU, nI, nJ, nK, nL, cV, cW, bA, nM, cX int32
	var gy, nN, gz, aa, aT, x, gA, ao, gB, nO, nP, gC, cY, cZ, c0, gD int32
	var nQ, nR, nS, nT, nU, c1, nV, nW, W, ap, gE, c2, gF, aU, bB, nX int32
	var c3, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, y, gG, aq, gH, n8 int32
	var n9, gI, c4, c5, c6, gJ, oa, ob, oc, od, oe, bC, aV, gK, aW, bD int32
	var of, c7, og, oh, oi, oj, ok, ol, om, on, oo, op, z, gL, ar, gM int32
	var oq, or, gN, c8, c9, da, gO, os, ot, ou, ov, ow, gP, bE, aX, gQ int32
	var aY, bF, ox, db, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, A, gR int32
	var as, gS, oI, oJ, gT, dc, dd, de, gU, oK, oL, oM, oN, oO, oP, oQ int32
	var oR, oS, df, gV, bG, aZ, gW, a0, bH, oT, dg, oU, oV, oW, oX, oY int32
	var oZ, o0, o1, o2, o3, B, gX, at, gY, o4, o5, gZ, dh, di, dj, g0 int32
	var o6, o7, o8, o9, pa, pb, X, pc, pd, au, pe, pf, pg, ph, pi, pj int32
	var g1, pk, pl, av, aw, ax, pm, pn, po, pp, g2, pq, pr, ps, pt int32
	var pu, dk, g3, g4, g5, g6, pv, g7, dl, g8, g9, ha, hb, pw, hc, dm int64
	var px, hd, dn, py, he, do, hf, hg, dp, pz, hh, hi, hj, dq, hk, dr int64
	var pA, ds, pB, hl, dt, pC, hm, du, hn, dv, ho, dw int64
	_, _, _, _, _, _ = ij, iR, k5, k9, la, ld
	N = 0
	g = m.G0
	d = g + -64
	m.G0 = d
	H = l1 & 3
	switch H - 1 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	default:
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l1&-4)+8))
	ab = hp
B:
	bL = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if bL == 0 {
		goto ag
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(hA)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if uint32(hB) <= uint32(dz) {
		goto ag
	}
	o = l1 & -4
	dA = bL + 8
	if dA != 0 {
		goto aH
	}
	bM = 4
aI:
	if bM != 0 {
		goto aJ
	}
	dB = 4
aK:
	hC = *(*int32)(unsafe.Add(a, uint32(dz<<2+dB)))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC&-8)+4)))
	if hD == 14 {
		goto aL
	}
	switch H {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
		bh = o
	}
aO:
	kM = *(*int32)(unsafe.Add(a, uint32(bh)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = kM
	eK = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eK
	kN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + -12
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	n = bh
	j = eK
	aJ = kO
	D = g + -4
C:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+43)))
	if kP&4 != 0 {
		goto aP
	}
	eN = 0
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eN
	*(*int32)(unsafe.Add(a, uint32(j))) = g + -24
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = g + -12
	switch H - 1 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	kR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = kR
	*(*int32)(unsafe.Add(a, uint32(j))) = g + -40
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g + -24
	kS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aM = kS
	aN = g + -32
D:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aM
	e2 = 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + e2
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g + -52
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = lo
	lp = m.G0
	c = lp - 80
	m.G0 = c
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e3 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lq
	e4 = *(*int32)(unsafe.Add(a, uint32(D)))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(e4+e2))))
	if lr&32 != 0 {
		goto aU
	}
aV:
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cE = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + cE | 4
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e6
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25512988
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = lt
	e7 = *(*int32)(unsafe.Add(a, uint32(D)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+cE)))
	if e8&96 != 0 {
		goto aW
	}
	e9 = e6
aX:
	if e9 != 0 {
		goto J
	}
	fa = c + 32
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[19])))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+1480))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(e7) | -498216206336
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fb = 48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + fb
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + fb
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = lw
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ly
	fc = c + 76
	fd = c + 56
	lz = *(*int32)(unsafe.Add(a, uint32(D)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	fe = *(*int32)(unsafe.Add(a, uint32(lC)+20))
	if fe != 0 {
		goto aY
	}
aZ:
	m.StepsLeft = b - 1
	lD = Fn6978(m, l0, D, fd, fc, fa)
	a = m.M
	b = m.StepsLeft
	lE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lH
	if lD != 0 {
		goto J
	}
	aO = 0
E:
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l9))) = ma
	W = aO
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	if W == 0 {
		goto a0
	}
	pB = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = pB | -498216206336
	ap = 0
	gE = 16
	c2 = c + gE
	gF = W + gE
	hl = *(*int64)(unsafe.Add(a, uint32(gF)))
	if uint64(hl) < 18446743571198377984 {
		goto p
	}
	aU = base.I32_wrap_i64(hl)
	bB = aU & -1048576
	nX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if nX != 0 {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bB)+32))
	nY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c3)+8))))
	if nY == 0 {
		goto p
	}
	nZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB+int32(uint32(aU)>>6)&16380-192)))))
	if int32(uint32(nZ)>>(uint(int32(uint32(aU)>>3))%32))&1 != 0 {
		goto p
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+16)))
	if n0 == 1 {
		goto a1
	}
a2:
	n5 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU&-4096)+4)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, n5, aU, n7)
	a = m.M
	b = m.StepsLeft
p:
	dt = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int64)(unsafe.Add(a, uint32(gF))) = dt
	if uint64(dt) < 18446743571198377984 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dt)&-1048576)))
	if y == 0 {
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(y)+188))
	if gG != W {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if uint32(ap) < uint32(aq) {
		goto a3
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(y)+196))
	gI = n9 + aq
	if uint32(gI) < uint32(ap) {
		goto K
	}
	c4 = 1
	c5 = gI
a4:
	if uint32(ap) < uint32(aq) {
		goto a5
	}
	c6 = aq
a6:
	*(*int32)(unsafe.Add(a, uint32(y)+192)) = c6
	if uint32(c4) < uint32(c5) {
		goto a7
	}
	gJ = c4
a8:
	*(*int32)(unsafe.Add(a, uint32(y)+196)) = gJ - c6
a9:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	pC = int64(*(*uint32)(unsafe.Add(a, uint32(aN))))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = pC | -498216206336
	aV = 1
	gK = bC + 24
	hm = *(*int64)(unsafe.Add(a, uint32(gK)))
	if uint64(hm) < 18446743571198377984 {
		goto q
	}
	aW = base.I32_wrap_i64(hm)
	bD = aW & -1048576
	of = *(*int32)(unsafe.Add(a, uint32(bD)))
	if of != 0 {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	og = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)+8))))
	if og == 0 {
		goto q
	}
	oh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD+int32(uint32(aW)>>6)&16380-192)))))
	if int32(uint32(oh)>>(uint(int32(uint32(aW)>>3))%32))&1 != 0 {
		goto q
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+16)))
	if oi == 1 {
		goto ba
	}
bb:
	on = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(aW&-4096)+4)))
	op = *(*int32)(unsafe.Add(a, uint32(oo<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, on, aW, op)
	a = m.M
	b = m.StepsLeft
q:
	du = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int64)(unsafe.Add(a, uint32(gK))) = du
	if uint64(du) < 18446743571198377984 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(du)&-1048576)))
	if z == 0 {
		goto d
	}
	gL = *(*int32)(unsafe.Add(a, uint32(z)+188))
	if gL != bC {
		goto L
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)+192))
	if uint32(aV) < uint32(ar) {
		goto bc
	}
	or = *(*int32)(unsafe.Add(a, uint32(z)+196))
	gN = or + ar
	if uint32(gN) < uint32(aV) {
		goto L
	}
	c8 = 2
	c9 = gN
bd:
	if uint32(aV) < uint32(ar) {
		goto be
	}
	da = ar
bf:
	*(*int32)(unsafe.Add(a, uint32(z)+192)) = da
	if uint32(c8) < uint32(c9) {
		goto bg
	}
	gO = c8
bh:
	*(*int32)(unsafe.Add(a, uint32(z)+196)) = gO - da
bi:
	gP = *(*int32)(unsafe.Add(a, uint32(g+-16)))
	if gP != 0 {
		goto bj
	}
bk:
	oP = *(*int32)(unsafe.Add(a, uint32(g+-44)))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+52))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+8))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+16))
	df = 0
	m.StepsLeft = b - 1
	gV = Fn1181(m, l0, oS, df, df)
	a = m.M
	b = m.StepsLeft
	if gV == df {
		X = ap
		goto ai
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(gV) | -498216206336
	aZ = 3
	gW = bG + 40
	ho = *(*int64)(unsafe.Add(a, uint32(gW)))
	if uint64(ho) < 18446743571198377984 {
		goto r
	}
	a0 = base.I32_wrap_i64(ho)
	bH = a0 & -1048576
	oT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if oT != 0 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bH)+32))
	oU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dg)+8))))
	if oU == 0 {
		goto r
	}
	oV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bH+int32(uint32(a0)>>6)&16380-192)))))
	if int32(uint32(oV)>>(uint(int32(uint32(a0)>>3))%32))&1 != 0 {
		goto r
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+16)))
	if oW == 1 {
		goto bl
	}
bm:
	o1 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(a0&-4096)+4)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, o1, a0, o3)
	a = m.M
	b = m.StepsLeft
r:
	dw = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(gW))) = dw
	if uint64(dw) < 18446743571198377984 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dw)&-1048576)))
	if B == 0 {
		goto e
	}
	gX = *(*int32)(unsafe.Add(a, uint32(B)+188))
	if gX != bG {
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)+192))
	if uint32(aZ) < uint32(at) {
		goto bn
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(B)+196))
	gZ = o5 + at
	if uint32(gZ) < uint32(aZ) {
		goto M
	}
	dh = 4
	di = gZ
bo:
	if uint32(aZ) < uint32(at) {
		goto bp
	}
	dj = at
bq:
	*(*int32)(unsafe.Add(a, uint32(B)+192)) = dj
	if uint32(dh) < uint32(di) {
		goto br
	}
	g0 = dh
bs:
	*(*int32)(unsafe.Add(a, uint32(B)+196)) = g0 - dj
bt:
	pb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = pb
ai:
	pc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pd
	m.G0 = c + 80
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	if X == 0 {
		goto bu
	}
	switch H - 1 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	default:
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if pe&64 != 0 {
		goto F
	}
	av = X
	aw = j
	ax = au
s:
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	pm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	pn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(pm))) = pn
	po = *(*int32)(unsafe.Add(a, uint32(d)+24))
	pp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(po))) = pp
	g2 = av
by:
	pq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	pr = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(pq))) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(d)+52))
	pt = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pt
	m.G0 = d - -64
	m.StepsLeft = b
	return g2
G:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8590670
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	bh = l1 & -4
	goto aO
aF:
	hy = *(*int32)(unsafe.Add(a, uint32(l1&-4)+24))
	ab = hy
	goto B
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(l1&-4)+60))
	dx = bI & 3
	if 2 <= uint32(dx) {
		goto bz
	}
	bK = bI & -4
	ht = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK)))))
	if ht&1 != 0 {
		goto bA
	}
	a1 = bK
bB:
	hv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)))))
	if hv&1 != 0 {
		goto bC
	}
	dy = a1
bD:
	hx = *(*int32)(unsafe.Add(a, uint32(dy+32)))
	ab = hx
	goto B
bz:
	if dx == 3 {
		goto G
	}
	bJ = bI & -4
	hq = 0
	hr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bJ)))))
	if hr&1 == hq {
		ab = bJ
		goto B
	}
	hs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bJ)))))
	ab = hs & -8
	goto B
bA:
	hu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK)))))
	a1 = hu & -8
	goto bB
bC:
	hw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)))))
	dy = hw & -8
	goto bD
aH:
	bM = dA
	goto aI
aJ:
	dB = bM
	goto aK
aL:
	switch H {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
	}
	hN = *(*int32)(unsafe.Add(a, uint32(o)+24))
	ac = hN
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	if bQ == 0 {
		goto ak
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(hP)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(hQ) <= uint32(dE) {
		goto ak
	}
	dF = bQ + 8
	if dF != 0 {
		goto bG
	}
	bR = 4
bH:
	if bR != 0 {
		goto bI
	}
	dG = 4
bJ:
	hR = *(*int32)(unsafe.Add(a, uint32(dE<<2+dG)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR&-8)))
	C = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = C
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(hS)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = hU
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = C
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + -24
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = g + -12
	dH = g + -4
	I = m.G0
	f = I + -64
	m.G0 = f
	dI = 32
	hV = m.G0
	h = hV - dI
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = a3
	hW = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(hW)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	m.StepsLeft = b - 1
	a4 = Fn6851(m, l0, 25380976, 8637760, h+16)
	a = m.M
	b = m.StepsLeft
	if a4 == a3 {
		goto bK
	}
	dJ = a4 + 16
	*(*int64)(unsafe.Add(a, uint32(dJ))) = -541165879296
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if dK&512 != 0 {
		goto bL
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 12
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h0
	bT = dJ
bN:
	h6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(bT))) = base.I64_extend_i32_u(dI|h6) | -541165879288
	h7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bU = h8
	bV = h7
	a6 = h9
al:
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU
	m.G0 = h + 32
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = a6
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I + -20
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = dO
	if a6 != 0 {
		goto bO
	}
	em = dO
	Y = N
	en = C
bP:
	*(*int32)(unsafe.Add(a, uint32(en))) = em
	m.G0 = f - -64
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Y
	if Y == 0 {
		be = N
		goto N
	}
	px = int64(*(*uint32)(unsafe.Add(a, uint32(d)+60)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = px | -498216206336
	aD = 0
	cb = g + -40
	eo = Y + 16
	hd = *(*int64)(unsafe.Add(a, uint32(eo)))
	if uint64(hd) < 18446743571198377984 {
		goto t
	}
	aE = base.I32_wrap_i64(hd)
	a9 = aE & -1048576
	jy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if jy != 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	jz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cc)+8))))
	if jz == 0 {
		goto t
	}
	jA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9+int32(uint32(aE)>>6)&16380-192)))))
	if int32(uint32(jA)>>(uint(int32(uint32(aE)>>3))%32))&1 != 0 {
		goto t
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+16)))
	if jB == 1 {
		goto bQ
	}
bR:
	jG = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(aE&-4096)+4)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, jG, aE, jI)
	a = m.M
	b = m.StepsLeft
t:
	dn = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(eo))) = dn
	if uint64(dn) < 18446743571198377984 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dn)&-1048576)))
	if s == 0 {
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(s)+188))
	if ep != Y {
		goto O
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)+192))
	if uint32(aD) < uint32(ah) {
		goto bS
	}
	jK = *(*int32)(unsafe.Add(a, uint32(s)+196))
	er = jK + ah
	if uint32(er) < uint32(aD) {
		goto O
	}
	cd = 1
	ce = er
bT:
	if uint32(aD) < uint32(ah) {
		goto bU
	}
	cf = ah
bV:
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = cf
	if uint32(cd) < uint32(ce) {
		goto bW
	}
	es = cd
bX:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = es - cf
bY:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if H == 2 {
		goto bZ
	}
	et = 12
b0:
	py = int64(*(*uint32)(unsafe.Add(a, uint32(o+et))))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = py | -498216206336
	aF = 1
	eu = ba + 24
	he = *(*int64)(unsafe.Add(a, uint32(eu)))
	if uint64(he) < 18446743571198377984 {
		goto u
	}
	aG = base.I32_wrap_i64(he)
	bb = aG & -1048576
	jQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if jQ != 0 {
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	jR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cg)+8))))
	if jR == 0 {
		goto u
	}
	jS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb+int32(uint32(aG)>>6)&16380-192)))))
	if int32(uint32(jS)>>(uint(int32(uint32(aG)>>3))%32))&1 != 0 {
		goto u
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+16)))
	if jT == 1 {
		goto b1
	}
b2:
	jY = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(aG&-4096)+4)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, jY, aG, j0)
	a = m.M
	b = m.StepsLeft
u:
	do = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(eu))) = do
	if uint64(do) < 18446743571198377984 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(do)&-1048576)))
	if t == 0 {
		goto g
	}
	ev = *(*int32)(unsafe.Add(a, uint32(t)+188))
	if ev != ba {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+192))
	if uint32(aF) < uint32(ai) {
		goto b3
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(t)+196))
	ex = j2 + ai
	if uint32(ex) < uint32(aF) {
		goto P
	}
	ch = 2
	ci = ex
b4:
	if uint32(aF) < uint32(ai) {
		goto b5
	}
	cj = ai
b6:
	*(*int32)(unsafe.Add(a, uint32(t)+192)) = cj
	if uint32(ch) < uint32(ci) {
		goto b7
	}
	ey = ch
b8:
	*(*int32)(unsafe.Add(a, uint32(t)+196)) = ey - cj
b9:
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	hf = *(*int64)(unsafe.Add(a, uint32(j8+16)))
	if hf&-4294967296 == -523986010112 {
		goto aj
	}
	ez = base.I32_wrap_i64(hf)
	if ez == 0 {
		goto aj
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ez)+52))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+16))
	ck = 0
	m.StepsLeft = b - 1
	eA = Fn1181(m, l0, kb, ck, ck)
	a = m.M
	b = m.StepsLeft
	if eA == ck {
		be = N
		goto N
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(eA) | -498216206336
	aH = 3
	eB = bc + 40
	hg = *(*int64)(unsafe.Add(a, uint32(eB)))
	if uint64(hg) < 18446743571198377984 {
		goto v
	}
	aI = base.I32_wrap_i64(hg)
	bd = aI & -1048576
	kc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if kc != 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(bd)+32))
	kd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl)+8))))
	if kd == 0 {
		goto v
	}
	ke = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd+int32(uint32(aI)>>6)&16380-192)))))
	if int32(uint32(ke)>>(uint(int32(uint32(aI)>>3))%32))&1 != 0 {
		goto v
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+16)))
	if kf == 1 {
		goto ca
	}
cb:
	kk = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(aI&-4096)+4)))
	km = *(*int32)(unsafe.Add(a, uint32(kl<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, kk, aI, km)
	a = m.M
	b = m.StepsLeft
v:
	dp = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(eB))) = dp
	if uint64(dp) < 18446743571198377984 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dp)&-1048576)))
	if u == 0 {
		goto h
	}
	eC = *(*int32)(unsafe.Add(a, uint32(u)+188))
	if eC != bc {
		goto Q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)+192))
	if uint32(aH) < uint32(aj) {
		goto cc
	}
	ko = *(*int32)(unsafe.Add(a, uint32(u)+196))
	eE = ko + aj
	if uint32(eE) < uint32(aH) {
		goto Q
	}
	cm = 4
	cn = eE
cd:
	if uint32(aH) < uint32(aj) {
		goto ce
	}
	co = aj
cf:
	*(*int32)(unsafe.Add(a, uint32(u)+192)) = co
	if uint32(cm) < uint32(cn) {
		goto cg
	}
	eF = cm
ch:
	*(*int32)(unsafe.Add(a, uint32(u)+196)) = eF - co
ci:
	switch H - 1 {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ku&64 != 0 {
		goto R
	}
S:
	ky = *(*int32)(unsafe.Add(a, uint32(d)+48))
	be = ky
N:
	g2 = be
	goto by
bF:
	bN = *(*int32)(unsafe.Add(a, uint32(o)+60))
	dC = bN & 3
	if 2 <= uint32(dC) {
		goto cl
	}
	bP = bN & -4
	hI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP)))))
	if hI&1 != 0 {
		goto cm
	}
	a2 = bP
cn:
	hK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)))))
	if hK&1 != 0 {
		goto co
	}
	dD = a2
cp:
	hM = *(*int32)(unsafe.Add(a, uint32(dD+32)))
	ac = hM
	goto H
bE:
	hE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = hE
	goto H
cl:
	if dC == 3 {
		goto G
	}
	bO = bN & -4
	hF = 0
	hG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bO)))))
	if hG&1 == hF {
		ac = bO
		goto H
	}
	hH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bO)))))
	ac = hH & -8
	goto H
cm:
	hJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP)))))
	a2 = hJ & -8
	goto cn
co:
	hL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)))))
	dD = hL & -8
	goto cp
bG:
	bR = dF
	goto bH
bI:
	dG = bR
	goto bJ
bK:
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	bU = hX
	bV = l0 + 12
	a6 = a3
	goto al
T:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = a4
	bS = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bS
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h1
	m.StepsLeft = b - 1
	h2 = Fn1962(m, l0, h+24)
	a = m.M
	b = m.StepsLeft
	h3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	h4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h5
	dM = 0
	if h2 != 0 {
		goto cq
	}
	a5 = dM
cr:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bS
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dN
	if a5 == 0 {
		bU = dN
		bV = bS
		a6 = dM
		goto al
	}
	bT = a5 + 16
	goto bN
bL:
	if dK&1024 == 0 {
		goto T
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+832)))
	if hY&1 != 0 {
		goto T
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+961)))
	if hZ != 0 {
		goto T
	}
	goto bM
cq:
	a5 = h3
	goto cr
bO:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	ia = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(ia)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	bW = I + -48
	m.StepsLeft = b - 1
	ad = Fn6851(m, l0, 25453984, 8637760, bW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ad
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I + -32
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = dP
	if ad != 0 {
		goto cs
	}
	ej = dP
	ek = N
	el = C
ct:
	*(*int32)(unsafe.Add(a, uint32(el))) = ej
	jw = *(*int32)(unsafe.Add(a, uint32(f)+48))
	jx = *(*int32)(unsafe.Add(a, uint32(f)+44))
	em = jw
	Y = ek
	en = jx
	goto bP
cs:
	pu = int64(*(*uint32)(unsafe.Add(a, uint32(f)+52)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = pu | -498216206336
	ay = 5
	dk = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(ad+56))) = dk
	if uint64(dk) < 18446743571198377984 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dk)&-1048576)))
	if p == 0 {
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if dQ != ad {
		goto U
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if uint32(ay) < uint32(ae) {
		goto cu
	}
	ic = *(*int32)(unsafe.Add(a, uint32(p)+196))
	dS = ic + ae
	if uint32(dS) < uint32(ay) {
		goto U
	}
	bX = 6
	bY = dS
cv:
	if uint32(ay) < uint32(ae) {
		goto cw
	}
	bZ = ae
cx:
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = bZ
	if uint32(bX) < uint32(bY) {
		goto cy
	}
	dT = bX
cz:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = dT - bZ
cA:
	dU = 0
	ij = 8637760
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[19])))
	im = m.G0
	k = im - 32
	m.G0 = k
	in = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dU
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = in
	dV = *(*int32)(unsafe.Add(a, _consts[14]))
	if dV == dU {
		goto cB
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	it = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	iu = Fn5881(m, l0, 25515592, is, dV, it, 0)
	a = m.M
	b = m.StepsLeft
	b0 = iu
cC:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = b0
	if b0 != 0 {
		goto am
	}
	P = 0
an:
	iv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(iv))) = iw
	m.G0 = k + 32
	if P == 0 {
		goto cD
	}
	pv = int64(*(*uint32)(unsafe.Add(a, uint32(dH))))
	*(*int64)(unsafe.Add(a, uint32(f))) = pv | -498216206336
	az = 4
	dZ = P + 48
	g7 = *(*int64)(unsafe.Add(a, uint32(dZ)))
	if uint64(g7) < 18446743571198377984 {
		goto w
	}
	aA = base.I32_wrap_i64(g7)
	a7 = aA & -1048576
	iy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if iy != 0 {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	iz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b1)+8))))
	if iz == 0 {
		goto w
	}
	iA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(aA)>>6)&16380-192)))))
	if int32(uint32(iA)>>(uint(int32(uint32(aA)>>3))%32))&1 != 0 {
		goto w
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+16)))
	if iB == 1 {
		goto cE
	}
cF:
	iG = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(aA&-4096)+4)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, iG, aA, iI)
	a = m.M
	b = m.StepsLeft
w:
	dl = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(dZ))) = dl
	if uint64(dl) < 18446743571198377984 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dl)&-1048576)))
	if q == 0 {
		goto j
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+188))
	if d0 != P {
		goto V
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if uint32(az) < uint32(af) {
		goto cG
	}
	iK = *(*int32)(unsafe.Add(a, uint32(q)+196))
	d2 = iK + af
	if uint32(d2) < uint32(az) {
		goto V
	}
	b2 = 5
	b3 = d2
cH:
	if uint32(az) < uint32(af) {
		goto cI
	}
	b4 = af
cJ:
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = b4
	if uint32(b2) < uint32(b3) {
		goto cK
	}
	d3 = b2
cL:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = d3 - b4
cM:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I + -48
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = iQ
	d4 = 0
	iR = 8637760
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[19])))
	iU = m.G0
	l = iU - 32
	m.G0 = l
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 12
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d4
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = iV
	d5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if d5 == d4 {
		goto cN
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i1 = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	i2 = Fn5881(m, l0, 25515592, i0, d5, i1, 0)
	a = m.M
	b = m.StepsLeft
	b5 = i2
cO:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = b5
	if b5 != 0 {
		goto ao
	}
	R = 0
ap:
	i3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i4
	m.G0 = l + 32
	if R == 0 {
		goto cP
	}
	pw = int64(*(*uint32)(unsafe.Add(a, uint32(dH))))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = pw | -498216206336
	aB = 4
	d9 = R + 48
	hc = *(*int64)(unsafe.Add(a, uint32(d9)))
	if uint64(hc) < 18446743571198377984 {
		goto x
	}
	aC = base.I32_wrap_i64(hc)
	a8 = aC & -1048576
	i6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if i6 != 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(a8)+32))
	i7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b6)+8))))
	if i7 == 0 {
		goto x
	}
	i8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8+int32(uint32(aC)>>6)&16380-192)))))
	if int32(uint32(i8)>>(uint(int32(uint32(aC)>>3))%32))&1 != 0 {
		goto x
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+16)))
	if i9 == 1 {
		goto cQ
	}
cR:
	je = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(aC&-4096)+4)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, je, aC, jg)
	a = m.M
	b = m.StepsLeft
x:
	dm = *(*int64)(unsafe.Add(a, uint32(I+-8)))
	*(*int64)(unsafe.Add(a, uint32(d9))) = dm
	if uint64(dm) < 18446743571198377984 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dm)&-1048576)))
	if r == 0 {
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if ea != R {
		goto W
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if uint32(aB) < uint32(ag) {
		goto cS
	}
	ji = *(*int32)(unsafe.Add(a, uint32(r)+196))
	ec = ji + ag
	if uint32(ec) < uint32(aB) {
		goto W
	}
	b7 = 5
	b8 = ec
cT:
	if uint32(aB) < uint32(ag) {
		goto cU
	}
	b9 = ag
cV:
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = b9
	if uint32(b7) < uint32(b8) {
		goto cW
	}
	ed = b7
cX:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = ed - b9
cY:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = jo
	ee = 0
	m.StepsLeft = b - 1
	jp = Fn1100(m, l0, I+-12, I+-40, I+-56, ee)
	a = m.M
	b = m.StepsLeft
	if jp == ee {
		ca = N
		goto aq
	}
	ef = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(ef+48))) = -539018395649
	ca = ef
aq:
	jq = *(*int32)(unsafe.Add(a, uint32(f)))
	jr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(jq))) = jr
	js = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eg = jt
	eh = js
	ei = ca
cZ:
	*(*int32)(unsafe.Add(a, uint32(eh))) = eg
	ju = *(*int32)(unsafe.Add(a, uint32(f)+36))
	jv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ej = ju
	ek = ei
	el = jv
	goto ct
c0:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto cA
U:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if id != 1 {
		goto i
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ad&-1048576)))
	if ie != 0 {
		goto i
	}
	if dQ != 0 {
		goto c1
	}
c2:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = ay
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = ad
	ih = *(*int32)(unsafe.Add(a, uint32(p)+172))
	ii = *(*int32)(unsafe.Add(a, uint32(p)+184))
	if uint32(ih) < uint32(ii) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 21)
	a = m.M
	b = m.StepsLeft
	goto i
cu:
	dR = 6
	if uint32(dR) < uint32(ae) {
		goto U
	}
	ib = *(*int32)(unsafe.Add(a, uint32(p)+196))
	bX = dR
	bY = ib + ae
	goto cv
cw:
	bZ = ay
	goto cx
cy:
	dT = bY
	goto cz
c1:
	m.StepsLeft = b - 1
	ig = Fn1126(m, p+160, p+188)
	a = m.M
	b = m.StepsLeft
	if ig == 0 {
		goto c0
	}
	goto c2
am:
	dX = 0
	m.StepsLeft = b - 1
	O = Fn3237(m, l0, 1, 0, k+20)
	a = m.M
	b = m.StepsLeft
	if O == dX {
		P = dX
		goto an
	}
	g3 = base.I64_extend_i32_u(int32(8))
	*(*int64)(unsafe.Add(a, uint32(O+16))) = g3 | -541165879296
	if base.B2i32(g3&96 == 0) == 0 {
		goto c3
	}
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(2974))
	m.StepsLeft = b - 1
	Fn1206(m, O, 1, k+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(O+32))) = 0
c4:
	dY = *(*int32)(unsafe.Add(a, uint32(il+448)))
	if dY != 0 {
		goto c5
	}
c6:
	P = O
	goto an
cB:
	io = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+72))
	iq = *(*int32)(unsafe.Add(a, uint32(ip+56)))
	dW = *(*int32)(unsafe.Add(a, uint32(iq+908)))
	if dW == 0 {
		m.StepsLeft = b - 1
		ir = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		b0 = ir
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dW
	goto am
c3:
	g4 = 0
	*(*int64)(unsafe.Add(a, uint32(O+32))) = g4
	g5 = int64(*(*uint32)(unsafe.Add(a, _consts[14])))
	if g5 == g4 {
		goto c7
	}
	g6 = g5 | -498216206336
c8:
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = g6
	m.StepsLeft = b - 1
	Fn1206(m, O, 1, k+24)
	a = m.M
	b = m.StepsLeft
	goto c4
c7:
	g6 = -532575944704
	goto c8
c5:
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(dY) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, O, 3, k+24)
	a = m.M
	b = m.StepsLeft
	goto c6
cD:
	ix = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	eg = ix
	eh = C
	ei = N
	goto cZ
cE:
	iC = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+68))
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE+172)))
	if iD != iF {
		goto w
	}
	goto cF
c9:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto cM
V:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if iL != 1 {
		goto j
	}
	iM = *(*int32)(unsafe.Add(a, uint32(P&-1048576)))
	if iM != 0 {
		goto j
	}
	if d0 != 0 {
		goto da
	}
db:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = az
	*(*int32)(unsafe.Add(a, uint32(q)+188)) = P
	iO = *(*int32)(unsafe.Add(a, uint32(q)+172))
	iP = *(*int32)(unsafe.Add(a, uint32(q)+184))
	if uint32(iO) < uint32(iP) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, q, 21)
	a = m.M
	b = m.StepsLeft
	goto j
cG:
	d1 = 5
	if uint32(d1) < uint32(af) {
		goto V
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(q)+196))
	b2 = d1
	b3 = iJ + af
	goto cH
cI:
	b4 = az
	goto cJ
cK:
	d3 = b3
	goto cL
da:
	m.StepsLeft = b - 1
	iN = Fn1126(m, q+160, q+188)
	a = m.M
	b = m.StepsLeft
	if iN == 0 {
		goto c9
	}
	goto db
ao:
	d7 = 0
	m.StepsLeft = b - 1
	Q = Fn3237(m, l0, 1, 0, l+20)
	a = m.M
	b = m.StepsLeft
	if Q == d7 {
		R = d7
		goto ap
	}
	g8 = base.I64_extend_i32_u(int32(8))
	*(*int64)(unsafe.Add(a, uint32(Q+16))) = g8 | -541165879296
	if base.B2i32(g8&96 == 0) == 0 {
		goto dc
	}
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(int32(2975))
	m.StepsLeft = b - 1
	Fn1206(m, Q, 1, l+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(Q+32))) = 0
dd:
	d8 = *(*int32)(unsafe.Add(a, uint32(iT+448)))
	if d8 != 0 {
		goto de
	}
df:
	R = Q
	goto ap
cN:
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	iY = *(*int32)(unsafe.Add(a, uint32(iX+56)))
	d6 = *(*int32)(unsafe.Add(a, uint32(iY+908)))
	if d6 == 0 {
		m.StepsLeft = b - 1
		iZ = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		b5 = iZ
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d6
	goto ao
dc:
	g9 = 0
	*(*int64)(unsafe.Add(a, uint32(Q+32))) = g9
	ha = int64(*(*uint32)(unsafe.Add(a, _consts[14])))
	if ha == g9 {
		goto dg
	}
	hb = ha | -498216206336
dh:
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = hb
	m.StepsLeft = b - 1
	Fn1206(m, Q, 1, l+24)
	a = m.M
	b = m.StepsLeft
	goto dd
dg:
	hb = -532575944704
	goto dh
de:
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(d8) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, Q, 3, l+24)
	a = m.M
	b = m.StepsLeft
	goto df
cP:
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	i5 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i5
	ca = N
	goto aq
cQ:
	ja = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+68))
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc+172)))
	if jb != jd {
		goto x
	}
	goto cR
di:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto cY
W:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if jj != 1 {
		goto k
	}
	jk = *(*int32)(unsafe.Add(a, uint32(R&-1048576)))
	if jk != 0 {
		goto k
	}
	if ea != 0 {
		goto dj
	}
dk:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+188)) = R
	jm = *(*int32)(unsafe.Add(a, uint32(r)+172))
	jn = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if uint32(jm) < uint32(jn) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, r, 21)
	a = m.M
	b = m.StepsLeft
	goto k
cS:
	eb = 5
	if uint32(eb) < uint32(ag) {
		goto W
	}
	jh = *(*int32)(unsafe.Add(a, uint32(r)+196))
	b7 = eb
	b8 = jh + ag
	goto cT
cU:
	b9 = aB
	goto cV
cW:
	ed = b8
	goto cX
dj:
	m.StepsLeft = b - 1
	jl = Fn1126(m, r+160, r+188)
	a = m.M
	b = m.StepsLeft
	if jl == 0 {
		goto di
	}
	goto dk
bQ:
	jC = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+68))
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE+172)))
	if jD != jF {
		goto t
	}
	goto bR
dl:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto bY
O:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if jL != 1 {
		goto f
	}
	jM = *(*int32)(unsafe.Add(a, uint32(Y&-1048576)))
	if jM != 0 {
		goto f
	}
	if ep != 0 {
		goto dm
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = aD
	*(*int32)(unsafe.Add(a, uint32(s)+188)) = Y
	jO = *(*int32)(unsafe.Add(a, uint32(s)+172))
	jP = *(*int32)(unsafe.Add(a, uint32(s)+184))
	if uint32(jO) < uint32(jP) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, s, 21)
	a = m.M
	b = m.StepsLeft
	goto f
bS:
	eq = 1
	if uint32(eq) < uint32(ah) {
		goto O
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(s)+196))
	cd = eq
	ce = jJ + ah
	goto bT
bU:
	cf = aD
	goto bV
bW:
	es = ce
	goto bX
dm:
	m.StepsLeft = b - 1
	jN = Fn1126(m, s+160, s+188)
	a = m.M
	b = m.StepsLeft
	if jN == 0 {
		goto dl
	}
	goto dn
bZ:
	et = 28
	goto b0
b1:
	jU = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+68))
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW+172)))
	if jV != jX {
		goto u
	}
	goto b2
do:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto b9
P:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if j3 != 1 {
		goto g
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(ba&-1048576)))
	if j4 != 0 {
		goto g
	}
	if ev != 0 {
		goto dp
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(t)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+192)) = aF
	*(*int32)(unsafe.Add(a, uint32(t)+188)) = ba
	j6 = *(*int32)(unsafe.Add(a, uint32(t)+172))
	j7 = *(*int32)(unsafe.Add(a, uint32(t)+184))
	if uint32(j6) < uint32(j7) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, t, 21)
	a = m.M
	b = m.StepsLeft
	goto g
b3:
	ew = 2
	if uint32(ew) < uint32(ai) {
		goto P
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(t)+196))
	ch = ew
	ci = j1 + ai
	goto b4
b5:
	cj = aF
	goto b6
b7:
	ey = ci
	goto b8
dp:
	m.StepsLeft = b - 1
	j5 = Fn1126(m, t+160, t+188)
	a = m.M
	b = m.StepsLeft
	if j5 == 0 {
		goto do
	}
	goto dq
ca:
	kg = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+68))
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki+172)))
	if kh != kj {
		goto v
	}
	goto cb
dr:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto ci
Q:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	if kp != 1 {
		goto h
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bc&-1048576)))
	if kq != 0 {
		goto h
	}
	if eC != 0 {
		goto ds
	}
dt:
	*(*int32)(unsafe.Add(a, uint32(u)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+192)) = aH
	*(*int32)(unsafe.Add(a, uint32(u)+188)) = bc
	ks = *(*int32)(unsafe.Add(a, uint32(u)+172))
	kt = *(*int32)(unsafe.Add(a, uint32(u)+184))
	if uint32(ks) < uint32(kt) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, u, 21)
	a = m.M
	b = m.StepsLeft
	goto h
cc:
	eD = 4
	if uint32(eD) < uint32(aj) {
		goto Q
	}
	kn = *(*int32)(unsafe.Add(a, uint32(u)+196))
	cm = eD
	cn = kn + aj
	goto cd
ce:
	co = aH
	goto cf
cg:
	eF = cn
	goto ch
ds:
	m.StepsLeft = b - 1
	kr = Fn1126(m, u+160, u+188)
	a = m.M
	b = m.StepsLeft
	if kr == 0 {
		goto dr
	}
	goto dt
R:
	m.StepsLeft = b - 1
	kx = Fn2493(m, l0, l1, g+-16)
	a = m.M
	b = m.StepsLeft
	if kx == 0 {
		be = N
		goto N
	}
	goto S
ck:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if kw != 1 {
		goto S
	}
	goto R
cj:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	if kv&64 != 0 {
		goto R
	}
	goto S
aN:
	bf = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bf
	kC = *(*int32)(unsafe.Add(a, uint32(o)+60))
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + -12
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = kD
	eH = -4
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = kC & eH
	cp = g + eH
	cq = *(*int32)(unsafe.Add(a, uint32(o)+60))
	eI = cq & 3
	if 2 <= uint32(eI) {
		goto du
	}
	cs = cq & -4
	kH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cs)))))
	if kH&1 != 0 {
		goto dv
	}
	bg = cs
dw:
	kJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)))))
	if kJ&1 != 0 {
		goto dx
	}
	eJ = bg
dy:
	kL = *(*int32)(unsafe.Add(a, uint32(eJ+32)))
	n = o
	j = bf
	aJ = kL
	D = cp
	goto C
aM:
	kz = *(*int32)(unsafe.Add(a, uint32(o)+44))
	pz = *(*int64)(unsafe.Add(a, uint32(kz-16)))
	*(*uint32)(unsafe.Add(a, uint32(d)+60)) = uint32(pz)
	eG = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eG
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + -12
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	n = o
	j = eG
	aJ = kB
	D = g + -4
	goto C
du:
	if eI == 3 {
		goto G
	}
	cr = cq & -4
	kE = 0
	kF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cr)))))
	if kF&1 == kE {
		n = o
		j = bf
		aJ = cr
		D = cp
		goto C
	}
	kG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cr)))))
	n = o
	j = bf
	aJ = kG & -8
	D = cp
	goto C
dv:
	kI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cs)))))
	bg = kI & -8
	goto dw
dx:
	kK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)))))
	eJ = kK & -8
	goto dy
aP:
	if H == 1 {
		goto dz
	}
	eL = 36
dA:
	if H != 0 {
		goto dB
	}
	eM = 24
dC:
	kQ = *(*int32)(unsafe.Add(a, uint32(n+eM)))
	eN = kQ
	goto aQ
dz:
	eL = 20
	goto dA
dB:
	eM = eL
	goto dC
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	lm = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = lm
	*(*int32)(unsafe.Add(a, uint32(j))) = g + -40
	ln = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aM = ln
	aN = g + -32
	goto D
aT:
	eQ = 0
	k2 = m.G0
	eR = 32
	J = k2 - eR
	m.G0 = J
	eS = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = eQ
	eT = n + eR
	m.StepsLeft = b - 1
	eU = Fn7352(m, eS, J+8)
	a = m.M
	b = m.StepsLeft
	if eU == eQ {
		br = eT
		goto X
	}
	ak = eS
	aK = eU
	bj = eT
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+24)))
	if uint32((k4-1)&255) < 2 {
		br = bj
		goto X
	}
	k5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aK)+280)), base.Ui32(int32(1))))
	eV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)+276))))
	bk = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	if bk != 0 {
		goto dE
	}
dF:
	k9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aK)+280)), base.Ui32(int32(1))))
I:
	cD = *(*int32)(unsafe.Add(a, uint32(bj)))
	eY = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	m.StepsLeft = b - 1
	eZ = Fn7352(m, eY, J+8)
	a = m.M
	b = m.StepsLeft
	if eZ != 0 {
		ak = eY
		aK = eZ
		bj = cD
		goto dD
	}
	br = cD
X:
	le = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	lf = Fn7170(m, le)
	a = m.M
	b = m.StepsLeft
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(li)+72))
	m.G0 = J + 32
	lk = *(*int32)(unsafe.Add(a, uint32(lj+56)))
	ll = *(*int32)(unsafe.Add(a, uint32(j)))
	e0 = lk + 836
	e1 = ll
	goto ar
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	kT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = kT
	*(*int32)(unsafe.Add(a, uint32(j))) = g + -40
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g + -24
	ct = g + -32
	cu = *(*int32)(unsafe.Add(a, uint32(n)+60))
	eO = cu & 3
	if 2 <= uint32(eO) {
		goto dG
	}
	cw = cu & -4
	kX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cw)))))
	if kX&1 != 0 {
		goto dH
	}
	bi = cw
dI:
	kZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)))))
	if kZ&1 != 0 {
		goto dJ
	}
	eP = bi
dK:
	k1 = *(*int32)(unsafe.Add(a, uint32(eP+32)))
	aM = k1
	aN = ct
	goto D
aS:
	e0 = n + 28
	e1 = g + -24
	goto ar
dG:
	if eO == 3 {
		goto G
	}
	cv = cu & -4
	kU = 0
	kV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cv)))))
	if kV&1 == kU {
		aM = cv
		aN = ct
		goto D
	}
	kW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cv)))))
	aM = kW & -8
	aN = ct
	goto D
dH:
	kY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cw)))))
	bi = kY & -8
	goto dI
dJ:
	k0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)))))
	eP = k0 & -8
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn10874(m, al, bn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	m.StepsLeft = b - 1
	Fn10874(m, aL, bk)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	la = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aK)+280)), base.Ui32(int32(1))))
	bn = *(*int32)(unsafe.Add(a, uint32(Z)+132))
	if bn == 0 {
		goto I
	}
	lb = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	bo = ak - lb
	lc = *(*int32)(unsafe.Add(a, uint32(Z)+128))
	bp = 0
	cA = bn
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(uint32(cA-bp)>>1) + bp
	if uint32(bn) <= uint32(al) {
		goto dL
	}
	bq = *(*int32)(unsafe.Add(a, uint32(lc+al<<2)))
	if bq != bo {
		goto dP
	}
	eW = 12
	m.StepsLeft = b - 1
	Fn7090(m, J+eW, Z+104, al, Z+84)
	a = m.M
	b = m.StepsLeft
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+20)))
	if uint32(eW) < uint32(eX) {
		goto I
	}
	if int32(1)<<(uint(eX)%32)&4246 != 0 {
		br = bj
		goto X
	}
	goto I
dE:
	k6 = *(*int32)(unsafe.Add(a, uint32(eV)))
	bl = 0
	cx = bk
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(uint32(cx-bl)>>1) + bl
	if uint32(bk) <= uint32(aL) {
		goto dM
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k6+aL<<2)))
	bm = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	k7 = base.B2i32(uint32(ak) < uint32(bm))
	if k7 == 0 {
		goto dR
	}
dS:
	if uint32(ak) < uint32(bm) {
		goto dT
	}
	cy = cx
dU:
	if uint32(ak) < uint32(bm) {
		goto dV
	}
	cz = aL + 1
dW:
	if cy != cz {
		bl = cz
		cx = cy
		goto dQ
	}
	goto dF
dR:
	k8 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if uint32(ak) < uint32(bm+k8) {
		goto dN
	}
	goto dS
dT:
	cy = aL
	goto dU
dV:
	cz = bl
	goto dW
dP:
	ld = base.B2i32(uint32(bo) < uint32(bq))
	if uint32(bo) < uint32(bq) {
		goto dX
	}
	cB = cA
dY:
	if uint32(bo) < uint32(bq) {
		goto dZ
	}
	cC = al + 1
d0:
	if cB != cC {
		bp = cC
		cA = cB
		goto dO
	}
	goto I
dX:
	cB = al
	goto dY
dZ:
	cC = bp
	goto d0
d1:
	if e5&32768 != 0 {
		goto d2
	}
	gs = 32
	cS = 0
	nx = m.G0
	i = nx - gs
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cS
	ny = 45
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(ny)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	m.StepsLeft = b - 1
	by = Fn6851(m, l0, 25380976, 8637760, i+16)
	a = m.M
	b = m.StepsLeft
	if by == cS {
		goto d3
	}
	gt = by + 16
	*(*int64)(unsafe.Add(a, uint32(gt))) = -541165879296
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if gu&512 != 0 {
		goto d4
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 12
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = nC
	cU = gt
d6:
	nI = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(cU))) = base.I64_extend_i32_u(gs|nI) | -541165879288
	nJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cV = nK
	cW = nJ
	bA = nL
as:
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV
	m.G0 = i + 32
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bA
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nM
	cX = 0
	if bA == cX {
		c1 = cX
		goto at
	}
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gy
	nN = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(nN)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	gz = c + 16
	m.StepsLeft = b - 1
	aa = Fn6851(m, l0, 25453984, 8637760, gz)
	a = m.M
	b = m.StepsLeft
	if aa == gy {
		c1 = cX
		goto at
	}
	pA = int64(*(*uint32)(unsafe.Add(a, uint32(c)+56)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = pA | -498216206336
	aT = 5
	ds = *(*int64)(unsafe.Add(a, uint32(gz)))
	*(*int64)(unsafe.Add(a, uint32(aa+56))) = ds
	if uint64(ds) < 18446743571198377984 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ds)&-1048576)))
	if x == 0 {
		goto l
	}
	gA = *(*int32)(unsafe.Add(a, uint32(x)+188))
	if gA != aa {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)+192))
	if uint32(aT) < uint32(ao) {
		goto d7
	}
	nP = *(*int32)(unsafe.Add(a, uint32(x)+196))
	gC = nP + ao
	if uint32(gC) < uint32(aT) {
		goto Y
	}
	cY = 6
	cZ = gC
d8:
	if uint32(aT) < uint32(ao) {
		goto d9
	}
	c0 = ao
ea:
	*(*int32)(unsafe.Add(a, uint32(x)+192)) = c0
	if uint32(cY) < uint32(cZ) {
		goto eb
	}
	gD = cY
ec:
	*(*int32)(unsafe.Add(a, uint32(x)+196)) = gD - c0
ed:
	*(*int64)(unsafe.Add(a, uint32(aa+48))) = -539018395649
	c1 = aa
at:
	nV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nW
	W = c1
	goto ah
aU:
	ls = *(*int32)(unsafe.Add(a, uint32(e4+32)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ls)+40))
	if e5&16384 != 0 {
		goto d1
	}
	goto aV
J:
	hh = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if hh&-4294967296 != -498216206336 {
		goto ee
	}
	fg = base.I32_wrap_i64(hh)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fg
	if fg != 0 {
		goto au
	}
ef:
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	lN = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	fi = *(*int32)(unsafe.Add(a, uint32(lN+56)))
	lO = *(*int32)(unsafe.Add(a, uint32(fi)+528))
	if lO != 0 {
		goto eg
	}
	fj = 0
	fk = fh + 72
	m.StepsLeft = b - 1
	lP = Fn6632(m, l0, fk, 66, 1)
	a = m.M
	b = m.StepsLeft
	if lP == fj {
		aO = fj
		goto E
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(fk)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ+56)))
	fl = lR
eh:
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+788))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fm
	if fm != 0 {
		goto au
	}
	aO = 0
	goto E
aW:
	e9 = e8 & cE
	goto aX
ei:
	m.StepsLeft = b - 1
	lI = m.T0[ff].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, D, fd, fc, fa)
	a = m.M
	b = m.StepsLeft
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lM
	if lI != 0 {
		goto J
	}
	aO = 0
	goto E
aY:
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	if ff != 0 {
		goto ei
	}
	goto aZ
au:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fn
	fo = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(fo)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	lS = 25513120
	bs = c + 48
	lT = m.G0
	K = lT - 16
	m.G0 = K
	cF = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	if fp == fo {
		goto ej
	}
	F = fp
ek:
	switch F {
	case 0, 9, 10, 11:
		goto el
	case 1:
		goto em
	case 2, 3, 4:
		S = 0
		T = F
		goto a
	case 5, 6, 7:
		goto en
	default:
	case 13, 14, 15:
		goto eo
	case 17, 18, 19:
		goto ep
	case 21, 22, 23:
		goto eq
	case 25, 26, 27:
		fr = F
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto ef
eg:
	fl = fi
	goto eh
er:
	aO = fD
	goto E
a:
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[65]))
	if ft == fs {
		cG = fs
		goto aw
	}
	fu = 0
	lV = *(*int32)(unsafe.Add(a, uint32(ft)+24))
	if lV == fu {
		cG = fu
		goto aw
	}
	lW = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if lW&128 != 0 {
		goto es
	}
	fv = 1
et:
	cG = fv
aw:
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	lY = *(*int32)(unsafe.Add(a, uint32(c+40)))
	lZ = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	m.StepsLeft = b - 1
	fw = Fn5881(m, l0, lS, lX, lY, S, lZ)
	a = m.M
	b = m.StepsLeft
	fx = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = fw
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K + 4
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = fy
	if fw != 0 {
		goto eu
	}
	fB = fy
	fC = fx
	fD = fn
ev:
	*(*int32)(unsafe.Add(a, uint32(fC))) = fB
	m.G0 = K + 16
	goto er
en:
	S = 2
	T = F
	goto a
av:
	S = 16
	T = fr
	goto a
ej:
	fq = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if 16 < uint32(fq) {
		fr = 25
		goto av
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[16]))))
	F = lU
	goto ek
eq:
	S = 12
	T = F
	goto a
ep:
	S = 8
	T = F
	goto a
em:
	S = 7
	T = F
	goto a
eo:
	S = 6
	T = F
	goto a
el:
	S = 4
	T = F
	goto a
es:
	fv = 2
	goto et
eu:
	fz = 1
	l2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if l2 != 0 {
		bt = fz
		goto Z
	}
	fA = *(*int32)(unsafe.Add(a, _consts[65]))
	if fA == 0 {
		goto ax
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(fA)+24))
	if l3 == 0 {
		goto ax
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if l4&16 == 0 {
		bt = fz
		goto Z
	}
ax:
	if cF == 0 {
		goto ew
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	bt = l5 & 1
Z:
	m.StepsLeft = b - 1
	l6 = Fn1633(m, l0, (T+cG)&255, bt, K+12, cF)
	a = m.M
	b = m.StepsLeft
	l7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fB = l8
	fC = l7
	fD = l6
	goto ev
ew:
	bt = 0
	goto Z
d2:
	mb = m.G0
	e = mb - 48
	m.G0 = e
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -523986010112
	fE = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e))) = fE
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = mc
	fF = *(*int32)(unsafe.Add(a, uint32(D)))
	fG = 16
	fH = *(*int32)(unsafe.Add(a, uint32(fF+fG)))
	if fH&96 != 0 {
		goto ex
	}
	fI = 0
ey:
	if fI != 0 {
		goto aa
	}
	fJ = e + 8
	md = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[19])))
	mf = *(*int32)(unsafe.Add(a, uint32(me)+1480))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fE
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(fF) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e
	mg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = mf
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = mg
	fK = e + 44
	fL = e + 24
	mh = *(*int32)(unsafe.Add(a, uint32(D)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	fM = *(*int32)(unsafe.Add(a, uint32(mk)+20))
	if fM != 0 {
		goto ez
	}
eA:
	m.StepsLeft = b - 1
	ml = Fn6978(m, l0, D, fL, fK, fJ)
	a = m.M
	b = m.StepsLeft
	mm = *(*int32)(unsafe.Add(a, uint32(e)+36))
	mn = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	mp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mp
	if ml != 0 {
		goto aa
	}
eB:
	nv = *(*int32)(unsafe.Add(a, uint32(e)))
	nw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nw
	cR = 0
ay:
	m.G0 = e + 48
	W = cR
	goto ah
aa:
	hi = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if hi&-4294967296 != -498216206336 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + 12
	fO = base.I32_wrap_i64(hi)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = fO
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = mw
	fP = e + 44
	if fO != 0 {
		fX = fP
		goto az
	}
	fQ = fP
eD:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	mx = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	fS = *(*int32)(unsafe.Add(a, uint32(mx+56)))
	my = *(*int32)(unsafe.Add(a, uint32(fS)+536))
	if my != 0 {
		goto eE
	}
	fT = fR + 72
	m.StepsLeft = b - 1
	mz = Fn6632(m, l0, fT, 67, 1)
	a = m.M
	b = m.StepsLeft
	if mz == 0 {
		goto eF
	}
	mA = *(*int32)(unsafe.Add(a, uint32(fT)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA+56)))
	fV = mB
eG:
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+800))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = fW
	if fW != 0 {
		fX = fQ
		goto az
	}
	E = 0
aA:
	mR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	mS = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(e)))
	mU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mU
	if E == 0 {
		goto eH
	}
	*(*int64)(unsafe.Add(a, uint32(E+56))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -532575944704
	aP = 6
	gg = e + 16
	gh = E + 64
	hj = *(*int64)(unsafe.Add(a, uint32(gh)))
	if uint64(hj) < 18446743571198377984 {
		goto y
	}
	aQ = base.I32_wrap_i64(hj)
	bw = aQ & -1048576
	mV = *(*int32)(unsafe.Add(a, uint32(bw)))
	if mV != 0 {
		goto y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bw)+32))
	mW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cJ)+8))))
	if mW == 0 {
		goto y
	}
	mX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bw+int32(uint32(aQ)>>6)&16380-192)))))
	if int32(uint32(mX)>>(uint(int32(uint32(aQ)>>3))%32))&1 != 0 {
		goto y
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+16)))
	if mY == 1 {
		goto eI
	}
eJ:
	m3 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ&-4096)+4)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, m3, aQ, m5)
	a = m.M
	b = m.StepsLeft
y:
	dq = *(*int64)(unsafe.Add(a, uint32(gg)))
	*(*int64)(unsafe.Add(a, uint32(gh))) = dq
	if uint64(dq) < 18446743571198377984 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dq)&-1048576)))
	if v == 0 {
		goto m
	}
	gi = *(*int32)(unsafe.Add(a, uint32(v)+188))
	if gi != E {
		goto ab
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)+192))
	if uint32(aP) < uint32(am) {
		goto eK
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(v)+196))
	gk = m7 + am
	if uint32(gk) < uint32(aP) {
		goto ab
	}
	cK = 7
	cL = gk
eL:
	if uint32(aP) < uint32(am) {
		goto eM
	}
	cM = am
eN:
	*(*int32)(unsafe.Add(a, uint32(v)+192)) = cM
	if uint32(cK) < uint32(cL) {
		goto eO
	}
	gl = cK
eP:
	*(*int32)(unsafe.Add(a, uint32(v)+196)) = gl - cM
eQ:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -532575944704
	aR = 7
	gm = E + 72
	hk = *(*int64)(unsafe.Add(a, uint32(gm)))
	if uint64(hk) < 18446743571198377984 {
		goto z
	}
	aS = base.I32_wrap_i64(hk)
	bx = aS & -1048576
	nd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if nd != 0 {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bx)+32))
	ne = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cN)+8))))
	if ne == 0 {
		goto z
	}
	nf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx+int32(uint32(aS)>>6)&16380-192)))))
	if int32(uint32(nf)>>(uint(int32(uint32(aS)>>3))%32))&1 != 0 {
		goto z
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+16)))
	if ng == 1 {
		goto eR
	}
eS:
	nl = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(aS&-4096)+4)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, nl, aS, nn)
	a = m.M
	b = m.StepsLeft
z:
	dr = *(*int64)(unsafe.Add(a, uint32(gg)))
	*(*int64)(unsafe.Add(a, uint32(gm))) = dr
	if uint64(dr) < 18446743571198377984 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dr)&-1048576)))
	if w == 0 {
		goto n
	}
	gn = *(*int32)(unsafe.Add(a, uint32(w)+188))
	if gn != E {
		goto ac
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)+192))
	if uint32(aR) < uint32(an) {
		goto eT
	}
	np = *(*int32)(unsafe.Add(a, uint32(w)+196))
	gq = np + an
	if uint32(gq) < uint32(aR) {
		goto ac
	}
	cO = 8
	cP = gq
eU:
	if uint32(aR) < uint32(an) {
		goto eV
	}
	cQ = an
eW:
	*(*int32)(unsafe.Add(a, uint32(w)+192)) = cQ
	if uint32(cO) < uint32(cP) {
		goto eX
	}
	gr = cO
eY:
	*(*int32)(unsafe.Add(a, uint32(w)+196)) = gr - cQ
eZ:
	cR = E
	goto ay
ex:
	fI = fH & fG
	goto ey
e0:
	m.StepsLeft = b - 1
	mq = m.T0[fN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, D, fL, fK, fJ)
	a = m.M
	b = m.StepsLeft
	mr = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ms = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(mr))) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	mu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mu
	if mq == 0 {
		goto eB
	}
	goto aa
ez:
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	if fN != 0 {
		goto e0
	}
	goto eA
az:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = fY
	fZ = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(fZ)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	mC = 25455592
	f0 = 16
	bu = e + f0
	mD = m.G0
	L = mD - f0
	m.G0 = L
	cH = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+8)))
	if f1 == fZ {
		goto e1
	}
	G = f1
e2:
	switch G {
	case 0, 9, 10, 11:
		goto e3
	case 1:
		goto e4
	case 2, 3, 4:
		U = 0
		V = G
		goto b
	case 5, 6, 7:
		goto e5
	default:
	case 13, 14, 15:
		goto e6
	case 17, 18, 19:
		goto e7
	case 21, 22, 23:
		goto e8
	case 25, 26, 27:
		f3 = G
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + 12
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = mv
	fQ = e + 44
	goto eD
eE:
	fV = fS
	goto eG
eF:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = fU
	E = fU
	goto aA
e9:
	E = gf
	goto aA
b:
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[68]))
	if f5 == f4 {
		cI = f4
		goto aC
	}
	f6 = 0
	mF = *(*int32)(unsafe.Add(a, uint32(f5)+24))
	if mF == f6 {
		cI = f6
		goto aC
	}
	mG = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if mG&128 != 0 {
		goto fa
	}
	f7 = 1
fb:
	cI = f7
aC:
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	mI = *(*int32)(unsafe.Add(a, uint32(fX)))
	mJ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	m.StepsLeft = b - 1
	f8 = Fn5881(m, l0, mC, mH, mI, U, mJ)
	a = m.M
	b = m.StepsLeft
	f9 = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f9
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = f8
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L + 4
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ga
	if f8 != 0 {
		goto fc
	}
	gd = ga
	ge = f9
	gf = fY
fd:
	*(*int32)(unsafe.Add(a, uint32(ge))) = gd
	m.G0 = L + 16
	goto e9
e5:
	U = 2
	V = G
	goto b
aB:
	U = 16
	V = f3
	goto b
e1:
	f2 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if 16 < uint32(f2) {
		f3 = 25
		goto aB
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+uint32(_consts[16]))))
	G = mE
	goto e2
e8:
	U = 12
	V = G
	goto b
e7:
	U = 8
	V = G
	goto b
e4:
	U = 7
	V = G
	goto b
e6:
	U = 6
	V = G
	goto b
e3:
	U = 4
	V = G
	goto b
fa:
	f7 = 2
	goto fb
fc:
	gb = 1
	mK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if mK != 0 {
		bv = gb
		goto ad
	}
	gc = *(*int32)(unsafe.Add(a, _consts[68]))
	if gc == 0 {
		goto aD
	}
	mL = *(*int32)(unsafe.Add(a, uint32(gc)+24))
	if mL == 0 {
		goto aD
	}
	mM = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if mM&16 == 0 {
		bv = gb
		goto ad
	}
aD:
	if cH == 0 {
		goto fe
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	bv = mN & 1
ad:
	m.StepsLeft = b - 1
	mO = Fn1633(m, l0, (V+cI)&255, bv, L+12, cH)
	a = m.M
	b = m.StepsLeft
	mP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gd = mQ
	ge = mP
	gf = mO
	goto fd
fe:
	bv = 0
	goto ad
eH:
	cR = 0
	goto ay
eI:
	mZ = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+68))
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1+172)))
	if m0 != m2 {
		goto y
	}
	goto eJ
ff:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto eQ
ab:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if m8 != 1 {
		goto m
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(E&-1048576)))
	if m9 != 0 {
		goto m
	}
	if gi != 0 {
		goto fg
	}
fh:
	*(*int32)(unsafe.Add(a, uint32(v)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+192)) = aP
	*(*int32)(unsafe.Add(a, uint32(v)+188)) = E
	nb = *(*int32)(unsafe.Add(a, uint32(v)+172))
	nc = *(*int32)(unsafe.Add(a, uint32(v)+184))
	if uint32(nb) < uint32(nc) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, v, 21)
	a = m.M
	b = m.StepsLeft
	goto m
eK:
	gj = 7
	if uint32(gj) < uint32(am) {
		goto ab
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(v)+196))
	cK = gj
	cL = m6 + am
	goto eL
eM:
	cM = aP
	goto eN
eO:
	gl = cL
	goto eP
fg:
	m.StepsLeft = b - 1
	na = Fn1126(m, v+160, v+188)
	a = m.M
	b = m.StepsLeft
	if na == 0 {
		goto ff
	}
	goto fh
eR:
	nh = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+68))
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj+172)))
	if ni != nk {
		goto z
	}
	goto eS
fi:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto eZ
ac:
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	if nq != 1 {
		goto n
	}
	nr = *(*int32)(unsafe.Add(a, uint32(E&-1048576)))
	if nr != 0 {
		goto n
	}
	if gn != 0 {
		goto fj
	}
fk:
	*(*int32)(unsafe.Add(a, uint32(w)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(w)+192)) = aR
	*(*int32)(unsafe.Add(a, uint32(w)+188)) = E
	nt = *(*int32)(unsafe.Add(a, uint32(w)+172))
	nu = *(*int32)(unsafe.Add(a, uint32(w)+184))
	if uint32(nt) < uint32(nu) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3388(m, w, 21)
	a = m.M
	b = m.StepsLeft
	goto n
eT:
	gp = 8
	if uint32(gp) < uint32(an) {
		goto ac
	}
	no = *(*int32)(unsafe.Add(a, uint32(w)+196))
	cO = gp
	cP = no + an
	goto eU
eV:
	cQ = aR
	goto eW
eX:
	gr = cP
	goto eY
fj:
	m.StepsLeft = b - 1
	ns = Fn1126(m, w+160, w+188)
	a = m.M
	b = m.StepsLeft
	if ns == 0 {
		goto fi
	}
	goto fk
d3:
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 4
	cV = nz
	cW = l0 + 12
	bA = cS
	goto as
ae:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = by
	cT = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cT
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = nD
	m.StepsLeft = b - 1
	nE = Fn1962(m, l0, i+24)
	a = m.M
	b = m.StepsLeft
	nF = *(*int32)(unsafe.Add(a, uint32(i)+24))
	nG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	nH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nH
	gw = 0
	if nE != 0 {
		goto fl
	}
	bz = gw
fm:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cT
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gx
	if bz == 0 {
		cV = gx
		cW = cT
		bA = gw
		goto as
	}
	cU = bz + 16
	goto d6
d4:
	if gu&1024 == 0 {
		goto ae
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+832)))
	if nA&1 != 0 {
		goto ae
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+961)))
	if nB != 0 {
		goto ae
	}
	goto d5
fl:
	bz = nF
	goto fm
fn:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto ed
Y:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if nQ != 1 {
		goto l
	}
	nR = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)))
	if nR != 0 {
		goto l
	}
	if gA != 0 {
		goto fo
	}
fp:
	*(*int32)(unsafe.Add(a, uint32(x)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(x)+192)) = aT
	*(*int32)(unsafe.Add(a, uint32(x)+188)) = aa
	nT = *(*int32)(unsafe.Add(a, uint32(x)+172))
	nU = *(*int32)(unsafe.Add(a, uint32(x)+184))
	if uint32(nT) < uint32(nU) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3388(m, x, 21)
	a = m.M
	b = m.StepsLeft
	goto l
d7:
	gB = 6
	if uint32(gB) < uint32(ao) {
		goto Y
	}
	nO = *(*int32)(unsafe.Add(a, uint32(x)+196))
	cY = gB
	cZ = nO + ao
	goto d8
d9:
	c0 = aT
	goto ea
eb:
	gD = cZ
	goto ec
fo:
	m.StepsLeft = b - 1
	nS = Fn1126(m, x+160, x+188)
	a = m.M
	b = m.StepsLeft
	if nS == 0 {
		goto fn
	}
	goto fp
a0:
	X = 0
	goto ai
a1:
	n1 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+68))
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3+172)))
	if n2 != n4 {
		goto p
	}
	goto a2
fq:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto a9
K:
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(y)+273)))
	if oa != 1 {
		goto c
	}
	ob = *(*int32)(unsafe.Add(a, uint32(W&-1048576)))
	if ob != 0 {
		goto c
	}
	if gG != 0 {
		goto fr
	}
fs:
	*(*int32)(unsafe.Add(a, uint32(y)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+192)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+188)) = W
	od = *(*int32)(unsafe.Add(a, uint32(y)+172))
	oe = *(*int32)(unsafe.Add(a, uint32(y)+184))
	if uint32(od) < uint32(oe) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, y, 21)
	a = m.M
	b = m.StepsLeft
	goto c
a3:
	gH = 1
	if uint32(gH) < uint32(aq) {
		goto K
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(y)+196))
	c4 = gH
	c5 = n8 + aq
	goto a4
a5:
	c6 = ap
	goto a6
a7:
	gJ = c5
	goto a8
fr:
	m.StepsLeft = b - 1
	oc = Fn1126(m, y+160, y+188)
	a = m.M
	b = m.StepsLeft
	if oc == 0 {
		goto fq
	}
	goto fs
ba:
	oj = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+68))
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol+172)))
	if ok != om {
		goto q
	}
	goto bb
ft:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto bi
L:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if os != 1 {
		goto d
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bC&-1048576)))
	if ot != 0 {
		goto d
	}
	if gL != 0 {
		goto fu
	}
fv:
	*(*int32)(unsafe.Add(a, uint32(z)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+192)) = aV
	*(*int32)(unsafe.Add(a, uint32(z)+188)) = bC
	ov = *(*int32)(unsafe.Add(a, uint32(z)+172))
	ow = *(*int32)(unsafe.Add(a, uint32(z)+184))
	if uint32(ov) < uint32(ow) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, z, 21)
	a = m.M
	b = m.StepsLeft
	goto d
bc:
	gM = 2
	if uint32(gM) < uint32(ar) {
		goto L
	}
	oq = *(*int32)(unsafe.Add(a, uint32(z)+196))
	c8 = gM
	c9 = oq + ar
	goto bd
be:
	da = aV
	goto bf
bg:
	gO = c9
	goto bh
fu:
	m.StepsLeft = b - 1
	ou = Fn1126(m, z+160, z+188)
	a = m.M
	b = m.StepsLeft
	if ou == 0 {
		goto ft
	}
	goto fv
bj:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(gP) | -498216206336
	aX = 2
	gQ = bE + 32
	hn = *(*int64)(unsafe.Add(a, uint32(gQ)))
	if uint64(hn) < 18446743571198377984 {
		goto A
	}
	aY = base.I32_wrap_i64(hn)
	bF = aY & -1048576
	ox = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ox != 0 {
		goto A
	}
	db = *(*int32)(unsafe.Add(a, uint32(bF)+32))
	oy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(db)+8))))
	if oy == 0 {
		goto A
	}
	oz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bF+int32(uint32(aY)>>6)&16380-192)))))
	if int32(uint32(oz)>>(uint(int32(uint32(aY)>>3))%32))&1 != 0 {
		goto A
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(db)+16)))
	if oA == 1 {
		goto fw
	}
fx:
	oF = *(*int32)(unsafe.Add(a, uint32(db)+4))
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(aY&-4096)+4)))
	oH = *(*int32)(unsafe.Add(a, uint32(oG<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, oF, aY, oH)
	a = m.M
	b = m.StepsLeft
A:
	dv = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int64)(unsafe.Add(a, uint32(gQ))) = dv
	if uint64(dv) < 18446743571198377984 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dv)&-1048576)))
	if A == 0 {
		goto o
	}
	gR = *(*int32)(unsafe.Add(a, uint32(A)+188))
	if gR != bE {
		goto af
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)+192))
	if uint32(aX) < uint32(as) {
		goto fy
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(A)+196))
	gT = oJ + as
	if uint32(gT) < uint32(aX) {
		goto af
	}
	dc = 3
	dd = gT
fz:
	if uint32(aX) < uint32(as) {
		goto fA
	}
	de = as
fB:
	*(*int32)(unsafe.Add(a, uint32(A)+192)) = de
	if uint32(dc) < uint32(dd) {
		goto fC
	}
	gU = dc
fD:
	*(*int32)(unsafe.Add(a, uint32(A)+196)) = gU - de
fE:
	goto bk
fw:
	oB = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+68))
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD+172)))
	if oC != oE {
		goto A
	}
	goto fx
fF:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto fE
af:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(A)+273)))
	if oK != 1 {
		goto o
	}
	oL = *(*int32)(unsafe.Add(a, uint32(bE&-1048576)))
	if oL != 0 {
		goto o
	}
	if gR != 0 {
		goto fG
	}
fH:
	*(*int32)(unsafe.Add(a, uint32(A)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(A)+192)) = aX
	*(*int32)(unsafe.Add(a, uint32(A)+188)) = bE
	oN = *(*int32)(unsafe.Add(a, uint32(A)+172))
	oO = *(*int32)(unsafe.Add(a, uint32(A)+184))
	if uint32(oN) < uint32(oO) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3388(m, A, 21)
	a = m.M
	b = m.StepsLeft
	goto o
fy:
	gS = 3
	if uint32(gS) < uint32(as) {
		goto af
	}
	oI = *(*int32)(unsafe.Add(a, uint32(A)+196))
	dc = gS
	dd = oI + as
	goto fz
fA:
	de = aX
	goto fB
fC:
	gU = dd
	goto fD
fG:
	m.StepsLeft = b - 1
	oM = Fn1126(m, A+160, A+188)
	a = m.M
	b = m.StepsLeft
	if oM == 0 {
		goto fF
	}
	goto fH
bl:
	oX = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+68))
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ+172)))
	if oY != o0 {
		goto r
	}
	goto bm
fI:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto bt
M:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+273)))
	if o6 != 1 {
		goto e
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(bG&-1048576)))
	if o7 != 0 {
		goto e
	}
	if gX != 0 {
		goto fJ
	}
fK:
	*(*int32)(unsafe.Add(a, uint32(B)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+192)) = aZ
	*(*int32)(unsafe.Add(a, uint32(B)+188)) = bG
	o9 = *(*int32)(unsafe.Add(a, uint32(B)+172))
	pa = *(*int32)(unsafe.Add(a, uint32(B)+184))
	if uint32(o9) < uint32(pa) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, B, 21)
	a = m.M
	b = m.StepsLeft
	goto e
bn:
	gY = 4
	if uint32(gY) < uint32(at) {
		goto M
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(B)+196))
	dh = gY
	di = o4 + at
	goto bo
bp:
	dj = aZ
	goto bq
br:
	g0 = di
	goto bs
fJ:
	m.StepsLeft = b - 1
	o8 = Fn1126(m, B+160, B+188)
	a = m.M
	b = m.StepsLeft
	if o8 == 0 {
		goto fI
	}
	goto fK
bu:
	av = 0
	aw = j
	ax = au
	goto s
F:
	m.StepsLeft = b - 1
	pi = Fn2493(m, l0, l1, g+-56)
	a = m.M
	b = m.StepsLeft
	pj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if pi != 0 {
		goto fL
	}
	g1 = 0
fM:
	pk = *(*int32)(unsafe.Add(a, uint32(d)))
	pl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = g1
	aw = pk
	ax = pl
	goto s
bw:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ph != 1 {
		av = X
		aw = j
		ax = au
		goto s
	}
	goto F
bx:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if pg&2 != 0 {
		goto F
	}
	av = X
	aw = j
	ax = au
	goto s
bv:
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	if pf&64 != 0 {
		goto F
	}
	av = X
	aw = j
	ax = au
	goto s
fL:
	g1 = pj
	goto fM
}
func Fn7217(m *base.Module, l0 int32, l1 int32) int32 {
	var aG uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ew, e, ex, bX, ey, ez, eA, j, bY, bZ, aH, aI, eB, eC, L int32
	var aJ, aK, aL, eD, eE, b0, b1, b2, eF, g, eG, C, b3, aM, aN, aO int32
	var eH, eI, eJ, N, aP, eK, c, D, eL, O, eM, eN, b4, k, t, b5 int32
	var b6, b7, b8, aQ, eO, b9, eP, eQ, P, ca, eR, cb, eS, eT, eU, eV int32
	var aR, ag, cc, eW, cd, ce, ah, eX, cf, cg, ch, ci, aS, aT, aU, aV int32
	var aW, eY, aX, ai, eZ, aY, aZ, e0, cj, ck, e1, e2, cl, e3, e4, cm int32
	var e5, e6, e7, e8, a0, e9, fa, cn, fb, fc, co, cp, cq, cr, cs, Q int32
	var ct, z, fd, fe, ff, R, cu, fg, fh, fi, fj, a1, aj, fk, d, cv int32
	var cw, a2, fl, cx, l, cy, a3, S, h, cz, E, cA, fm, fn, cB, a4 int32
	var a5, a6, cC, fo, fp, fq, fr, fs, ft, fu, a7, cD, fv, q, fw, cE int32
	var cF, T, fx, a8, A, a9, fy, fz, cG, cH, fA, fB, fC, fD, fE, fF int32
	var ba, fG, bb, fH, bc, cI, bd, fI, be, cJ, cK, cL, cM, cN, fJ, fK int32
	var cO, cP, ak, bf, cQ, fL, u, fM, fN, fO, fP, fQ, cR, cS, fR, cT int32
	var fS, cU, bg, fT, n, cV, bh, U, i, cW, F, cX, fU, fV, cY, bi int32
	var bj, bk, cZ, fW, fX, fY, fZ, f0, c0, c1, f1, c2, f2, f3, f4, bl int32
	var f5, f6, bm, f7, f8, V, f9, al, am, c3, G, c4, ga, gb, gc, bn int32
	var gd, c5, ge, gf, gg, gh, gi, gj, gk, gl, f, c6, gm, gn, gp, bo int32
	var c7, c8, gq, gr, gs, gt, gu, gv, c9, gw, gx, r, da, gy, gz, gA int32
	var gB, gC, bp, db, gD, gE, gF, bq, gG, gH, gI, br, H, gJ, dc, bs int32
	var bt, dd, gK, W, de, gL, df, gM, bu, o, an, gN, dg, gO, gP, gQ int32
	var gR, gS, dh, gT, di, dj, dk, gU, gV, dl, gW, dm, dn, bv, bw, gX int32
	var s, gY, do, bx, dp, dq, dr, by, gZ, g0, ds, g1, g2, dt, g3, g4 int32
	var g5, g6, du, bz, g7, g8, g9, dv, ha, B, X, bA, dw, v, hb, dx int32
	var hc, ao, dy, dz, bB, dA, ap, hd, he, hf, dB, I, hg, hh, aq, dC int32
	var hi, hj, bC, hk, hl, hm, dD, hn, ho, hp, hq, hr, Y, ar, Z, dE int32
	var hs, dF, dG, dH, dI, dJ, bD, aa, ht, as, hu, dK, dL, bE, dM, hv int32
	var hw, hx, dN, J, hy, hz, at, dO, hA, hB, bF, hC, hD, hE, dP, hF int32
	var hG, hH, hI, au, av, bG, dQ, dR, hJ, hK, dS, hL, hM, aw, ax, dT int32
	var hN, dU, hO, hP, hQ, hR, w, bH, hS, hT, dV, dW, hU, hV, dX, hW int32
	var hX, dY, hY, hZ, h0, h1, bI, h2, h3, dZ, h4, h5, h6, bJ, h7, h8 int32
	var ab, bK, bL, bM, h9, ia, bN, ac, ib, bO, ad, ic, bP, d0, d1, id int32
	var d2, d3, ie, ig, ih, x, d4, ii, d5, d6, y, d7, ij, ik, d8, il int32
	var im, d9, ea, eb, ec, ed, ay, in, ee, io, ip, az, iq, ir int32
	var is, aA, ef, eg, it, bQ, eh, ei, bR, aB, iu, iv, ej, bS, iw, ek int64
	var bT, ae, aC, ix, iy, el, aD, iz, em, bU, iA, en, iB, aE, iC, iD int64
	var iE, iF, bV, iG, iH, eo, ep, iI, iJ, iK, iL, iM, bW, eq, er, p int64
	var iN, es, et int64
	var eu, iO, aF, ev, af float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eT, eU, eV, eZ, e9, fb, fM, fN, fO, gx, gG, g7, h2, h4, ii
	K = 0
	ew = m.G0
	e = ew - 48
	m.G0 = e
	ex = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(ex-8)))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bX
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ez == K {
		goto U
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(bX+16)))
	eB = *(*int32)(unsafe.Add(a, uint32(aI)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	L = *(*int32)(unsafe.Add(a, uint32(eC)))
	if base.B2i32(L != 25489032)&base.B2i32(L != 25489056) == 0 {
		goto V
	}
	aJ = aI + 16
	if base.B2i32(L == 25454080)|base.B2i32(L == 25454032) == 0 {
		goto W
	}
X:
	is = *(*int64)(unsafe.Add(a, uint32(aJ)+24))
	if is&7 != 4 {
		goto i
	}
	aK = aJ
	aL = -56
s:
	eD = *(*int32)(unsafe.Add(a, uint32(aK)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aL+eD))))
	b0 = 25518392
	b1 = 8535901
	b2 = e + 24
	eF = m.G0
	g = eF - 48
	m.G0 = g
	switch eE {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8599583
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8607926
	base.Wasm_trap_unreachable()
	for {
	}
h:
	iq = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ir = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(iq))) = ir
	m.G0 = e + 48
	m.StepsLeft = b
	return az
U:
	eA = m.G0
	j = eA - 144
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 1
	bY = j + 96
	m.StepsLeft = b - 1
	Fn1068(m, bY, j+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	bZ = j + 48
	m.StepsLeft = b - 1
	Fn1068(m, bZ, j+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(j))) = 8401973
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bY
	m.StepsLeft = b - 1
	Fn1069(m, l0, 2, j)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + 144
	az = K
	goto h
V:
	aK = aI + 16
	aL = 48
	goto s
W:
	if L != 25454056 {
		aK = aJ
		aL = 48
		goto s
	}
	goto X
aa:
	if N == 0 {
		az = K
		goto h
	}
	eh = *(*int64)(unsafe.Add(a, uint32(e)+24))
	aP = 0
	eK = m.G0
	c = eK - 112
	m.G0 = c
	D = e + 44
	eL = *(*int32)(unsafe.Add(a, uint32(D)))
	O = *(*int32)(unsafe.Add(a, uint32(eL+16)))
	eM = *(*int32)(unsafe.Add(a, uint32(O)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	b4 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if base.B2i32(b4 != 25489032)&base.B2i32(b4 != 25489056) == aP {
		goto ab
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fc
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = O
	iw = *(*int64)(unsafe.Add(a, uint32(O+40)))
	if iw&7 != 4 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(O+16)))
	cp = *(*int32)(unsafe.Add(a, uint32(co-4)))
	cq = -1
	cr = *(*int32)(unsafe.Add(a, uint32(co-52)))
	cs = cr & 255
	if cp&int32(int64(cq<<(uint(cs)%32))^int64(cq)) != 0 {
		goto ac
	}
	ek = -1
	bT = base.I64_extend_i32_u(int32(uint32(cp) >> (uint(cs) % 32)))
	ae = eh + bT
	if uint64(ae) < uint64(bT) {
		bW = ek
		goto t
	}
	Q = c + 108
	aC = base.I64_extend_i32_u(cr)
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	z = *(*int32)(unsafe.Add(a, uint32(ct+16)))
	fd = *(*int32)(unsafe.Add(a, uint32(ct+32)))
	if fd != 0 {
		goto j
	}
	fe = *(*int32)(unsafe.Add(a, uint32(z)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	R = *(*int32)(unsafe.Add(a, uint32(ff)))
	if base.B2i32(base.B2i32(R == 25454080)|base.B2i32(R == 25454032) == 0)&base.B2i32(R != 25454056) != 0 {
		goto j
	}
	ix = *(*int64)(unsafe.Add(a, uint32(z+40)))
	if ix&7 != 4 {
		goto a
	}
	cu = 16
	fg = *(*int32)(unsafe.Add(a, uint32(z+cu)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg-cu))))
	if fh != 0 {
		goto j
	}
	if base.B2i32(R != 25489032)&base.B2i32(R != 25489056) == 0 {
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(z)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	a1 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if base.B2i32(a1 == 25454080)|base.B2i32(a1 == 25454032)|base.B2i32(a1 == 25454056) != 0 {
		goto ad
	}
u:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	aj = c + 8
	fk = m.G0
	d = fk - 96
	m.G0 = d
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	el = *(*int64)(unsafe.Add(a, uint32(cv+40)))
	if el&64 != 0 {
		bm = aP
		goto v
	}
	if el&7 != 4 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv+16)))
	a2 = *(*int32)(unsafe.Add(a, uint32(cw-40)))
	fl = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if a2 != fl {
		goto ae
	}
	aD = *(*int64)(unsafe.Add(a, uint32(aj)))
	iz = *(*int64)(unsafe.Add(a, uint32(cw-48)))
	if uint64(iz) < uint64(aD) {
		bm = aP
		goto v
	}
	if 4294967295 < uint64(aD) {
		goto w
	}
	cx = a2 & 255
	em = base.I64_extend_i32_u(int32(1)<<(uint(cx)%32)) * (aD & 4294967295)
	if base.I32_wrap_i64(int64(uint64(em)>>32)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l0
	m.StepsLeft = b - 1
	l = Fn11186(m, l0, 8637760, 8, 4, 25454032)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto af
	}
ag:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+796))
	if fu != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = l0 + 12
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 84
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = fG
	if l == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = a2
	en = base.I64_extend_i32_u(int32(base.Ui32(int32(2147483647)) >> (uint(cx) % 32)))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = en
	if uint64(en) < uint64(aD) {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Q)))
	iB = *(*int64)(unsafe.Add(a, uint32(cL+40)))
	if iB&7 != 4 {
		goto a
	}
	cM = 16
	cN = *(*int32)(unsafe.Add(a, uint32(cL+cM)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cN-52)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(cN-56))))
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aE
	iC = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d))) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = iF
	cO = 0
	m.StepsLeft = b - 1
	cP = Fn5302(m, fK, fJ, d+cM, d, d+40, d+32)
	a = m.M
	b = m.StepsLeft
	if cP == cO {
		bl = cO
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bf = base.I32_wrap_i64(em)
	if bf == 0 {
		n = ak
		goto k
	}
	cQ = ak & -1048576
	fL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if fL != 0 {
		n = ak
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(cQ)+32))
	fM = 48
	fN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+48))))
	fO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(u)+48)), base.Ui32(bf)))
	fP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+48))))
	fQ = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if uint32(fP) < uint32(fQ) {
		n = ak
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	cS = u + 60
	fR = *(*int32)(unsafe.Add(a, uint32(cR)+968))
	if fR != 0 {
		goto y
	}
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+48)))))
	fS = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	if cU == -1 {
		goto al
	}
	bg = cU
am:
	if uint32(cT) < uint32(bg) {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3485(m, cR+832, u, 5, cT, bg)
	a = m.M
	b = m.StepsLeft
y:
	fT = *(*int32)(unsafe.Add(a, uint32(d)+92))
	n = fT
k:
	cV = 40
	bh = n + cV
	*(*int64)(unsafe.Add(a, uint32(bh))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(n+24))) = base.I64_extend_i32_u(bf)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -532575944704
	U = 2
	bV = *(*int64)(unsafe.Add(a, uint32(d+cV)))
	*(*int64)(unsafe.Add(a, uint32(n+32))) = bV
	if uint64(bV) < 18446743571198377984 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bV)&-1048576)))
	if i == 0 {
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if cW != n {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(U) < uint32(F) {
		goto an
	}
	fV = *(*int32)(unsafe.Add(a, uint32(i)+196))
	cY = fV + F
	if uint32(cY) < uint32(U) {
		goto l
	}
	bi = 3
	bj = cY
ao:
	if uint32(U) < uint32(F) {
		goto ap
	}
	bk = F
aq:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = bk
	if uint32(bi) < uint32(bj) {
		goto ar
	}
	cZ = bi
as:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = cZ - bk
at:
	*(*int64)(unsafe.Add(a, uint32(n+16))) = base.I64_extend_i32_u(cP + 56)
	iG = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = iG&4294967288 | -541165879292
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+24)))
	if c1 != 0 {
		goto au
	}
av:
	m.StepsLeft = b - 1
	Fn5281(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bl = f4
x:
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f6
	bm = bl
v:
	m.G0 = d + 96
	al = bm
aw:
	if al == 0 {
		bW = ek
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	c3 = am + 16
	eo = *(*int64)(unsafe.Add(a, uint32(c3)))
	if uint64(eo) < 18446743571198377984 {
		goto f
	}
	G = base.I32_wrap_i64(eo)
	c4 = G & -1048576
	ga = *(*int32)(unsafe.Add(a, uint32(c4)))
	if ga != 0 {
		goto f
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c4)+32))
	gc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gb)+8))))
	if gc == 0 {
		goto f
	}
	bn = G & -1048576
	gd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn|int32(uint32(G)>>6)&16380-192)))))
	if int32(uint32(gd)>>(uint(int32(uint32(G)>>3))%32))&1 != 0 {
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bn)+32))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+16)))
	if ge == 1 {
		goto ax
	}
ay:
	gj = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(G&-4096)+4)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, gj, G, gl)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(c3))) = base.I64_extend_i32_u(al) | -498216206336
	f = *(*int32)(unsafe.Add(a, uint32(al&-1048576)))
	if f == 0 {
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if c6 != am {
		goto az
	}
	gm = *(*int32)(unsafe.Add(a, uint32(f)+192))
	switch gm {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
az:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if gq != 1 {
		goto b
	}
	gr = *(*int32)(unsafe.Add(a, uint32(am&-1048576)))
	if gr != 0 {
		goto b
	}
	if c6 != 0 {
		goto aC
	}
aD:
	*(*int64)(unsafe.Add(a, uint32(f)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = am
	gt = *(*int32)(unsafe.Add(a, uint32(f)+172))
	gu = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(gt) < uint32(gu) {
		goto b
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	if gv == 0 {
		goto aE
	}
aF:
	r = *(*int32)(unsafe.Add(a, uint32(f)+256))
	da = *(*int32)(unsafe.Add(a, uint32(r)+144))
	gy = *(*int32)(unsafe.Add(a, uint32(da)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+968))
	if gz == 3 {
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(r)+204))
	if gA != 99 {
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r)+208)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bp = gC - 1
	db = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(db) <= uint32(bp) {
		goto aG
	}
	gD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(gD+bp<<2)))
	*(*int32)(unsafe.Add(a, uint32(r)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(r))) = gE - -1048576
	gF = *(*int32)(unsafe.Add(a, uint32(da)))
	bq = *(*int32)(unsafe.Add(a, uint32(gF)+68))
	gG = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bq)+1260)), base.Ui32(int32(1))))
	gH = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bq)+1276)), uint32(gH))
	m.StepsLeft = b - 1
	Fn7353(m, bq)
	a = m.M
	b = m.StepsLeft
b:
	gI = *(*int32)(unsafe.Add(a, uint32(D)))
	ep = *(*int64)(unsafe.Add(a, uint32(gI+24)))
	if ep&-4294967296 == -523986010112 {
		goto z
	}
	br = base.I32_wrap_i64(ep)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = br
	H = *(*int32)(unsafe.Add(a, uint32(br)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(br)+24)))
	if H != 0 {
		goto aH
	}
	dc = 0
aI:
	bs = dc << 2
	bt = H + bs
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bt
	dd = bt + bs
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dd
	if H == 0 {
		goto A
	}
	gK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1 < uint32(gK) {
		goto A
	}
	W = H + 4
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = W + bs
	if uint32(de) < uint32(dd) {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = de
A:
	m.StepsLeft = b - 1
	Fn7169(m, c+44)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if df == gM {
		goto z
	}
	bu = df
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(bu)))
	if o == 0 {
		goto d
	}
	an = o & -1048576
	gN = *(*int32)(unsafe.Add(a, uint32(an)))
	if gN != 0 {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(an)+32))
	gO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dg)+8))))
	if gO != 0 {
		goto aN
	}
	dh = an - -64
	gT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dh+int32(uint32(o)>>6)&16380-256)))))
	di = int32(uint32(o) >> 3)
	if int32(uint32(gT)>>(uint(di)%32))&1 != 0 {
		goto d
	}
	dj = 1
	dk = di&131071 + dj
	gU = 0
	gV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dh+int32(uint32(dk)>>3)&32764-256)))))
	if int32(uint32(gV)>>(uint(dk)%32))&dj == gU {
		goto d
	}
	dl = 7
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	dm = *(*int32)(unsafe.Add(a, uint32(gW<<2)+uint32(_consts[18])))
	if uint32(dl) <= uint32(dm) {
		goto aO
	}
	dn = dm
aP:
	bv = o | dn
	bw = 0
	gX = m.G0
	s = gX - 16
	m.G0 = s
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(bw)
	gY = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gY+172)))
	if do != 0 {
		goto aQ
	}
	dr = bw
aR:
	by = bv & -1048576
	gZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if gZ == 0 {
		goto aS
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bv&-8-8)))
	ds = g0 & -4
aT:
	g1 = *(*int32)(unsafe.Add(a, uint32(ds)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	if g2 != 1 {
		goto aU
	}
	du = dr
aV:
	if du == 0 {
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bz == 0 {
		goto B
	}
	g7 = 8
	g8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)+8))))
	g9 = g8 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bz)+8)), uint32(g9))
B:
	m.G0 = s + 16
d:
	ha = *(*int32)(unsafe.Add(a, uint32(bu)))
	B = *(*int32)(unsafe.Add(a, uint32(ha+16)))
	X = *(*int32)(unsafe.Add(a, uint32(B)+96))
	bA = *(*int32)(unsafe.Add(a, uint32(X)+288))
	dw = *(*int32)(unsafe.Add(a, uint32(bA)+68))
	if dw == 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(D)))
	hb = *(*int32)(unsafe.Add(a, uint32(bA)+344))
	dx = B + hb
	hc = *(*int32)(unsafe.Add(a, uint32(dx)+176))
	if v == hc {
		goto aW
	}
	dF = bA
	dG = X
	dH = dw
aX:
	if uint32(dH) < 2 {
		goto C
	}
	dI = dF
	dJ = 1
	bD = B + 212
	aa = dG
aY:
	aG++
	if aG&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = *(*int32)(unsafe.Add(a, uint32(dI)+344))
	as = bD + ht
	hu = *(*int32)(unsafe.Add(a, uint32(as-16)))
	if v == hu {
		goto aZ
	}
	bG = aa
a0:
	dQ = dJ + 1
	dR = *(*int32)(unsafe.Add(a, uint32(bG)+288))
	hJ = *(*int32)(unsafe.Add(a, uint32(dR)+68))
	if uint32(dQ) < uint32(hJ) {
		dI = dR
		dJ = dQ
		bD = bD + 20
		aa = bG
		goto aY
	}
C:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dS = 4
	hL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aw = hK + dS
	ax = hL + dS
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(hM) <= uint32(aw) {
		goto a2
	}
	dT = 4
	hN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(hN) < 2 {
		aw = aw + dT
		ax = ax + dT
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aw
	m.StepsLeft = b - 1
	Fn7169(m, c+44)
	a = m.M
	b = m.StepsLeft
	dU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dU != hO {
		bu = dU
		goto aM
	}
z:
	bW = bT
t:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+100))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hQ
	eq = bW
a3:
	m.G0 = c + 112
	er = 4294967295
	p = eq & er
	if p == er {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 52
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bJ = *(*int32)(unsafe.Add(a, uint32(h6+16)))
	h7 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	ab = *(*int32)(unsafe.Add(a, uint32(h8)))
	if base.B2i32(ab != 25489032)&base.B2i32(ab != 25489056) == 0 {
		goto a5
	}
	bK = bJ + 16
	if base.B2i32(ab == 25454080)|base.B2i32(ab == 25454032) == 0 {
		goto a6
	}
a7:
	iN = *(*int64)(unsafe.Add(a, uint32(bK)+24))
	if iN&7 != 4 {
		goto i
	}
	bL = bK
	bM = -56
D:
	h9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bM+h9))))
	switch ia {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8599583
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = g + 48
	goto aa
ba:
	*(*int64)(unsafe.Add(a, uint32(b2))) = base.I64_trunc_sat_f64_u(af) & 4294967295
	N = 1
	goto g
Z:
	m.StepsLeft = b - 1
	C = Fn5385(m, l0, aH)
	a = m.M
	b = m.StepsLeft
	b3 = 32
	aM = l0 + b3
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g + b3
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aN
	if C == 0 {
		goto bb
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if 2 < uint32(aO) {
		goto E
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if eH&8 != 0 {
		goto E
	}
	if aO == 0 {
		bQ = 0
		goto F
	}
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(C)+8)))
	if aO != 2 {
		bQ = eg
		goto F
	}
	it = int64(*(*uint32)(unsafe.Add(a, uint32(C)+12)))
	bQ = it<<32 | eg
F:
	*(*int64)(unsafe.Add(a, uint32(b2))) = bQ
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	N = 1
	goto g
Y:
	aA = *(*int64)(unsafe.Add(a, uint32(aH)))
	if uint64(aA) <= 18446743536838639615 {
		goto bc
	}
	m.StepsLeft = b - 1
	eG = Fn1672(m, l0, aH, g+32)
	a = m.M
	b = m.StepsLeft
	if eG == 0 {
		goto bd
	}
	iO = *(*float64)(unsafe.Add(a, uint32(g)+32))
	aF = iO
be:
	ef = base.I64_reinterpret_f64(aF)
	if ef == int64(-9223372036854775807-1) {
		af = float64(0)
		goto G
	}
	if 9218868437227405311 < uint64(ef&9223372036854775807) {
		goto H
	}
	ev = float64(0)
	if base.F64_eq(aF, ev) != 0 {
		af = ev
		goto G
	}
	af = base.F64_add(base.F64_trunc(aF), float64(0))
G:
	if base.F64_lt(af, float64(0)) != 0 {
		goto H
	}
	if base.F64_gt(af, float64(4.294967295e+09)) == 0 {
		goto ba
	}
H:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	m.StepsLeft = b - 1
	Fn1071(m, l0, 382, g)
	a = m.M
	b = m.StepsLeft
bd:
	N = 0
	goto g
bc:
	if uint64(aA) < 18446743528248705024 {
		goto bf
	}
	eu = base.F64_convert_i32_s(base.I32_wrap_i64(aA))
bg:
	aF = eu
	goto be
bf:
	eu = base.F64_reinterpret_i64(aA)
	goto bg
bb:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	N = 0
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b0
	m.StepsLeft = b - 1
	Fn1071(m, l0, 382, g+16)
	a = m.M
	b = m.StepsLeft
	eI = *(*int32)(unsafe.Add(a, uint32(g)+32))
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eJ
	N = 0
	goto g
a:
	goto i
bh:
	hT = m.G1
	dV = 40
	*(*int32)(unsafe.Add(a, uint32(hT+dV))) = b5
	dW = 8530256
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU+dV)))
	m.StepsLeft = b - 1
	dX = Fn927(m, hV)
	a = m.M
	b = m.StepsLeft
	hW = *(*int32)(unsafe.Add(a, _consts[28]))
	if hW < 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	hX = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dY = hX
bj:
	hY = *(*int32)(unsafe.Add(a, _consts[29]))
	hZ = *(*int32)(unsafe.Add(a, _consts[30]))
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if h0 == 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	h1 = Fn1018(m, dW)
	a = m.M
	b = m.StepsLeft
	bI = 25925896
	m.StepsLeft = b - 1
	h2 = Fn985(m, dW, h1, 1, bI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bI)
	a = m.M
	b = m.StepsLeft
bk:
	m.StepsLeft = b - 1
	h3 = Fn1018(m, dX)
	a = m.M
	b = m.StepsLeft
	dZ = 25925896
	m.StepsLeft = b - 1
	h4 = Fn985(m, dX, h3, 1, dZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = hZ
	*(*int32)(unsafe.Add(a, _consts[29])) = hY
	if base.B2i32(dY == 0) == 0 {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8613530
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8607159
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8613530
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	hR = m.G0
	w = hR - 1056
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 8579281
	bH = w + 32
	m.StepsLeft = b - 1
	Fn3720(m, bH, 8452071, w+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	hS = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn973(m, hS, 8631474, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = bH
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	k = *(*int32)(unsafe.Add(a, uint32(O+16)))
	t = k + 24
	m.StepsLeft = b - 1
	b5 = Fn1044(m, t)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		goto bh
	}
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	b7 = -1
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	aQ = b8 & 255
	if b6&int32(int64(b7<<(uint(aQ)%32))^int64(b7)) != 0 {
		goto bn
	}
	ei = -1
	bR = base.I64_extend_i32_u(int32(uint32(b6) >> (uint(aQ) % 32)))
	aB = eh + bR
	if uint64(aB) < uint64(bR) {
		bS = ei
		goto J
	}
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	b9 = *(*int32)(unsafe.Add(a, uint32(eO+16)))
	eP = *(*int32)(unsafe.Add(a, uint32(b9)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	P = *(*int32)(unsafe.Add(a, uint32(eQ)))
	ca = 0
	if base.B2i32(P == 25489032)|base.B2i32(P == 25489056)|base.B2i32(base.B2i32(P == 25454080)|base.B2i32(P == 25454032) == ca)&base.B2i32(P != 25454056) == ca {
		goto bq
	}
br:
	eR = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if eR != b8 {
		goto bo
	}
	iv = *(*int64)(unsafe.Add(a, uint32(k)+56))
	if uint64(iv) < uint64(aB) {
		bS = ei
		goto J
	}
	if 4294967295 < uint64(aB) {
		goto I
	}
	ej = base.I64_extend_i32_u(int32(1)<<(uint(aQ)%32)) * (aB & 4294967295)
	if base.I32_wrap_i64(int64(uint64(ej)>>32)) != 0 {
		goto I
	}
	cb = base.I32_wrap_i64(ej)
	eS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if cb != eS {
		goto bs
	}
bt:
	bS = bR
J:
	aR = 0
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	cc = ag & 128
	eW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cd = ag & 15
	if cd == aR {
		aT = aR
		aU = aR
		goto m
	}
	ce = m.G1
	ah = ce + 52
	eX = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if eX != cf&1073741823 {
		aY = 63
		goto n
	}
	if ag&3 != 1 {
		goto K
	}
	cg = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if cg == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = cg - 1
	aZ = 0
bu:
	if aZ == 0 {
		eq = bS
		goto a3
	}
	e0 = m.G1
	cj = 40
	*(*int32)(unsafe.Add(a, uint32(e0+cj))) = aZ
	ck = 8530192
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+cj)))
	m.StepsLeft = b - 1
	cl = Fn927(m, e2)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, _consts[28]))
	if e3 < 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	e4 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cm = e4
bw:
	e5 = *(*int32)(unsafe.Add(a, _consts[29]))
	e6 = *(*int32)(unsafe.Add(a, _consts[30]))
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if e7 == 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	e8 = Fn1018(m, ck)
	a = m.M
	b = m.StepsLeft
	a0 = 25925896
	m.StepsLeft = b - 1
	e9 = Fn985(m, ck, e8, 1, a0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, a0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, a0)
	a = m.M
	b = m.StepsLeft
bx:
	m.StepsLeft = b - 1
	fa = Fn1018(m, cl)
	a = m.M
	b = m.StepsLeft
	cn = 25925896
	m.StepsLeft = b - 1
	fb = Fn985(m, cl, fa, 1, cn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = e6
	*(*int32)(unsafe.Add(a, _consts[29])) = e5
	if base.B2i32(cm == 0) == 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	iu = *(*int64)(unsafe.Add(a, uint32(b9+40)))
	if iu&7 != 4 {
		goto a
	}
	goto br
bs:
	eT = 8
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	eV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(cb))
	goto bt
n:
	aZ = aY
	goto bu
m:
	aV = k + 28
bA:
	aG++
	if aG&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	eY = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aV))), base.Ui32(aW), base.Ui32(aT)))
	if aW != eY {
		goto bA
	}
	aX = 0
	if base.B2i32(cd == aX)|base.B2i32(cc == aX) == aX {
		goto bB
	}
bC:
	ai = 0
	if base.B2i32(eW == ai)&base.B2i32(ai <= aW) != 0 {
		aY = ai
		goto n
	}
	eZ = base.AtomicNotify(m, aV, int32(0), int32(1))
	aY = ai
	goto n
K:
	if cc != 0 {
		goto bD
	}
bE:
	ch = cf << 1 & (ag << 29) >> 31 & 2147483647
	ci = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aS
	if aS == ce+124 {
		aT = ch
		aU = ah
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aS-4))) = ci
	aT = ch
	aU = ah
	goto m
bD:
	*(*int32)(unsafe.Add(a, uint32(ah)+80)) = k + 40
	goto bE
bB:
	*(*int32)(unsafe.Add(a, uint32(aU)+80)) = 0
	goto bC
bv:
	cm = 0
	goto bw
by:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bz
j:
	f7 = *(*int32)(unsafe.Add(a, uint32(z)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	V = *(*int32)(unsafe.Add(a, uint32(f8)))
	if base.B2i32(V != 25489032)&base.B2i32(V != 25489056) == 0 {
		goto L
	}
	if base.B2i32(V == 25454080)|base.B2i32(V == 25454032) == 0 {
		goto bF
	}
bG:
	iH = *(*int64)(unsafe.Add(a, uint32(z+16)+24))
	if iH&7 != 4 {
		goto a
	}
L:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aC
	m.StepsLeft = b - 1
	f9 = Fn5287(m, c+24, Q, l0)
	a = m.M
	b = m.StepsLeft
	al = f9
	goto aw
ad:
	iy = *(*int64)(unsafe.Add(a, uint32(z+40)))
	if iy&7 != 4 {
		goto a
	}
	goto u
ak:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8590102
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8607159
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cy = 40
	a3 = l + cy
	*(*int64)(unsafe.Add(a, uint32(a3))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(l+24))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -532575944704
	S = 2
	bU = *(*int64)(unsafe.Add(a, uint32(d+cy)))
	*(*int64)(unsafe.Add(a, uint32(l+32))) = bU
	if uint64(bU) < 18446743571198377984 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bU)&-1048576)))
	if h == 0 {
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if cz != l {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(S) < uint32(E) {
		goto bH
	}
	fn = *(*int32)(unsafe.Add(a, uint32(h)+196))
	cB = fn + E
	if uint32(cB) < uint32(S) {
		goto o
	}
	a4 = 3
	a5 = cB
bI:
	if uint32(S) < uint32(E) {
		goto bJ
	}
	a6 = E
bK:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = a6
	if uint32(a4) < uint32(a5) {
		goto bL
	}
	cC = a4
bM:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = cC - a6
bN:
	*(*int64)(unsafe.Add(a, uint32(l+16))) = 0
	iA = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = iA&4294967288 | -541165879294
	goto ag
bO:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto bN
o:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if fo != 1 {
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if fp != 0 {
		goto e
	}
	if cz != 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = l
	fr = *(*int32)(unsafe.Add(a, uint32(h)+172))
	fs = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(fr) < uint32(fs) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto e
bH:
	cA = 3
	if uint32(cA) < uint32(E) {
		goto o
	}
	fm = *(*int32)(unsafe.Add(a, uint32(h)+196))
	a4 = cA
	a5 = fm + E
	goto bI
bJ:
	a6 = S
	goto bK
bL:
	cC = a5
	goto bM
bP:
	m.StepsLeft = b - 1
	fq = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if fq == 0 {
		goto bO
	}
	goto bQ
ah:
	a7 = d - -64
	cD = 0
	fv = m.G0
	q = fv - 16
	m.G0 = q
	fw = *(*int32)(unsafe.Add(a, uint32(a7)))
	cE = *(*int32)(unsafe.Add(a, uint32(fw)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+248))
	*(*int32)(unsafe.Add(a, uint32(cE)+248)) = cD
	if cF == cD {
		goto M
	}
	T = *(*int32)(unsafe.Add(a, uint32(a7)))
	fx = *(*int32)(unsafe.Add(a, uint32(T)+1100))
	if 1 < fx {
		goto M
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(T)+160))
	*(*int32)(unsafe.Add(a, uint32(T)+160)) = a8 + 1
	A = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+84))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1304)))
	if fy != 0 {
		ba = a8
		goto N
	}
	fz = *(*int32)(unsafe.Add(a, uint32(A)+1100))
	if fz == 4 {
		ba = a8
		goto N
	}
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+1304)) = uint8(cG)
	cH = 12
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A + cH
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cF
	fA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q + 4
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(A)+88))
	m.StepsLeft = b - 1
	Fn5501(m, fB, A, q+cH)
	a = m.M
	b = m.StepsLeft
	fC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(a9)+1304)) = uint8(fE)
	fF = *(*int32)(unsafe.Add(a, uint32(T)+160))
	ba = fF - cG
N:
	*(*int32)(unsafe.Add(a, uint32(T)+160)) = ba
M:
	m.G0 = q + 16
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bb = l0 + 1104
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bb == fH {
		goto bR
	}
bS:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bd = l0 + 1128
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if bd == fI {
		goto bT
	}
bU:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = cK
	bl = cK
	goto x
bR:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bc + 3936
	cI = *(*int32)(unsafe.Add(a, uint32(bc)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cI
	*(*int32)(unsafe.Add(a, uint32(cI))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+3940)) = bb
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = be + 3816
	cJ = *(*int32)(unsafe.Add(a, uint32(be)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cJ
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bd
	*(*int32)(unsafe.Add(a, uint32(be)+3820)) = bd
	goto bU
al:
	bg = fS
	goto am
bV:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto at
l:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if fW != 1 {
		goto c
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if fX != 0 {
		goto c
	}
	if cW != 0 {
		goto bW
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = n
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+172))
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(fZ) < uint32(f0) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto c
an:
	cX = 3
	if uint32(cX) < uint32(F) {
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bi = cX
	bj = fU + F
	goto ao
ap:
	bk = U
	goto aq
ar:
	cZ = bj
	goto as
bW:
	m.StepsLeft = b - 1
	fY = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if fY == 0 {
		goto bV
	}
	goto bX
au:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	c2 = 16
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+c2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(c0+c2)))
	base.MemoryCopy(m, f2, f3, c1)
	goto av
bF:
	if V != 25454056 {
		goto L
	}
	goto bG
ax:
	gf = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+68))
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh+172)))
	if gg != gi {
		goto f
	}
	goto ay
O:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = 0
	c7 = 1
	if uint32(bo) <= uint32(c7) {
		goto bY
	}
	c8 = bo
bZ:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = c8
	goto b
aA:
	gp = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bo = gp
	goto O
aB:
	gn = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bo = gn + 1
	goto O
bY:
	c8 = c7
	goto bZ
aC:
	m.StepsLeft = b - 1
	gs = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		goto bp
	}
	goto aD
aE:
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+272)) = uint8(c9)
	gw = *(*int32)(unsafe.Add(a, uint32(f)+252))
	gx = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(gw)+2284)), base.Ui32(c9)))
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn10874(m, bp, db)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	dc = int32(1) << (uint(32-gJ) % 32)
	goto aI
aK:
	gL = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(gL) < 2 {
		W = W + 4
		goto aJ
	}
	goto aL
aN:
	gP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(gP)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto d
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR<<2)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	Fn3508(m, gQ, o, gS)
	a = m.M
	b = m.StepsLeft
	goto d
aO:
	dn = dl
	goto aP
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(do)+76))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bx
	if bx != 0 {
		goto b0
	}
b1:
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(dq)
	dr = dq
	goto aR
b0:
	dp = 0
	m.StepsLeft = b - 1
	Fn1154(m, bx, 8495374, dp, s+8, 31, dp)
	a = m.M
	b = m.StepsLeft
	goto b1
b2:
	dv = 0
	m.StepsLeft = b - 1
	Fn10874(m, dv, dv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ds = by + 32
	goto aT
aU:
	dt = *(*int32)(unsafe.Add(a, uint32(by)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(dt)+3444))
	if g3 == 0 {
		goto b2
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(dt)+3440))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	m.StepsLeft = b - 1
	Fn3524(m, g5, bv)
	a = m.M
	b = m.StepsLeft
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	du = g6
	goto aV
aW:
	ao = dx + 176
	dy = 16
	dz = v + dy
	bB = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = bB + dy
	ap = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ap
	iI = *(*int64)(unsafe.Add(a, uint32(bB+40)))
	if iI&7 == 4 {
		goto b3
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bB+24)))
	dB = hf
b4:
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = dB
	I = *(*int32)(unsafe.Add(a, uint32(dz)))
	hg = *(*int32)(unsafe.Add(a, uint32(I)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	aq = *(*int32)(unsafe.Add(a, uint32(hh)))
	dC = 0
	if base.B2i32(base.B2i32(aq == 25454080)|base.B2i32(aq == 25454032) == dC)&base.B2i32(aq != 25454056) == dC {
		goto b5
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I+16)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if hk != 0 {
		goto b6
	}
b7:
	if aq == 25489056 {
		goto b8
	}
	hr = *(*int32)(unsafe.Add(a, uint32(I+24)))
	Y = hr
	ar = ap
	Z = X
p:
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(B))) = ar
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+288))
	hs = *(*int32)(unsafe.Add(a, uint32(dE)+68))
	dF = dE
	dG = Z
	dH = hs
	goto aX
b3:
	hd = *(*int32)(unsafe.Add(a, uint32(dA)))
	he = *(*int32)(unsafe.Add(a, uint32(hd-8)))
	dB = he
	goto b4
P:
	hn = *(*int32)(unsafe.Add(a, uint32(dD)))
	Y = hn - 65536
	ar = ap
	Z = X
	goto p
b6:
	hm = *(*int32)(unsafe.Add(a, uint32(v+32)))
	if hm != 0 {
		goto b7
	}
	dD = bC + 88
	goto P
b9:
	hl = *(*int32)(unsafe.Add(a, uint32(I+16)))
	dD = hl - 8
	goto P
b5:
	iJ = *(*int64)(unsafe.Add(a, uint32(I+40)))
	if iJ&7 == 4 {
		goto ca
	}
cb:
	hj = *(*int32)(unsafe.Add(a, uint32(I+24)))
	Y = hj
	ar = ap
	Z = X
	goto p
ca:
	hi = *(*int32)(unsafe.Add(a, uint32(v+32)))
	if hi == 0 {
		goto b9
	}
	goto cb
b8:
	ho = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bC)+8))))
	hp = *(*int32)(unsafe.Add(a, uint32(B)+96))
	hq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	Y = ho
	ar = hq
	Z = hp
	goto p
aZ:
	dK = 16
	dL = v + dK
	bE = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = bE + dK
	iK = *(*int64)(unsafe.Add(a, uint32(dM)))
	*(*uint32)(unsafe.Add(a, uint32(as-12))) = uint32(iK)
	iL = *(*int64)(unsafe.Add(a, uint32(bE+40)))
	if iL&7 == 4 {
		goto cc
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bE+24)))
	dN = hx
cd:
	*(*int32)(unsafe.Add(a, uint32(as))) = dN
	J = *(*int32)(unsafe.Add(a, uint32(dL)))
	hy = *(*int32)(unsafe.Add(a, uint32(J)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	at = *(*int32)(unsafe.Add(a, uint32(hz)))
	dO = 0
	if base.B2i32(base.B2i32(at == 25454080)|base.B2i32(at == 25454032) == dO)&base.B2i32(at != 25454056) == dO {
		goto ce
	}
	bF = *(*int32)(unsafe.Add(a, uint32(J+16)))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if hC != 0 {
		goto cf
	}
cg:
	if at == 25489056 {
		goto ch
	}
	hI = *(*int32)(unsafe.Add(a, uint32(J+24)))
	au = hI
	av = aa
q:
	*(*int32)(unsafe.Add(a, uint32(as-8))) = au
	bG = av
	goto a0
cc:
	hv = *(*int32)(unsafe.Add(a, uint32(dM)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv-8)))
	dN = hw
	goto cd
Q:
	hF = *(*int32)(unsafe.Add(a, uint32(dP)))
	au = hF - 65536
	av = aa
	goto q
cf:
	hE = *(*int32)(unsafe.Add(a, uint32(v+32)))
	if hE != 0 {
		goto cg
	}
	dP = bF + 88
	goto Q
ci:
	hD = *(*int32)(unsafe.Add(a, uint32(J+16)))
	dP = hD - 8
	goto Q
ce:
	iM = *(*int64)(unsafe.Add(a, uint32(J+40)))
	if iM&7 == 4 {
		goto cj
	}
ck:
	hB = *(*int32)(unsafe.Add(a, uint32(J+24)))
	au = hB
	av = aa
	goto q
cj:
	hA = *(*int32)(unsafe.Add(a, uint32(v+32)))
	if hA == 0 {
		goto ci
	}
	goto ck
ch:
	hG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bF)+8))))
	hH = *(*int32)(unsafe.Add(a, uint32(B)+96))
	au = hG
	av = hH
	goto q
bi:
	dY = 0
	goto bj
bl:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bm
a4:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8396298
	m.StepsLeft = b - 1
	Fn11038(m, l0, 379, e, 3)
	a = m.M
	b = m.StepsLeft
	az = K
	goto h
R:
	io = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(io))) = ip
	az = ee
	goto h
S:
	in = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(in-16))) = et
	ee = 1
	goto R
a8:
	if uint64(p) < 2147483648 {
		goto cl
	}
	es = base.I64_reinterpret_f64(base.F64_convert_i64_u(p))
cm:
	et = es
	goto S
cn:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ee = K
	goto R
a9:
	bN = 0
	if p == 0 {
		goto co
	}
	ii = base.B2i32(uint64(p) < 4294967296)
	if uint64(p) < 4294967296 {
		goto cp
	}
	d5 = 2
cq:
	d6 = 0
	m.StepsLeft = b - 1
	y = Fn5350(m, l0, d5, d6, bN)
	a = m.M
	b = m.StepsLeft
	if y == d6 {
		ed = bN
		goto cr
	}
	d7 = y + 8
	ij = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(ik) < 3 {
		goto cs
	}
	d8 = ij
ct:
	*(*uint32)(unsafe.Add(a, uint32(d8))) = uint32(p)
	if uint64(p) < 4294967296 {
		goto cu
	}
	il = *(*int32)(unsafe.Add(a, uint32(y)+8))
	im = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(im) < 3 {
		goto cv
	}
	d9 = il
cw:
	ea = d9
	eb = base.I32_wrap_i64(int64(uint64(p) >> 32))
	ec = y
cx:
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = eb
	ed = ec
cr:
	ay = ed
T:
	if ay == 0 {
		goto cn
	}
	et = base.I64_extend_i32_u(ay) | -493921239040
	goto S
a5:
	bL = bJ + 16
	bM = 48
	goto D
a6:
	if ab != 25454056 {
		bL = bK
		bM = 48
		goto D
	}
	goto a7
co:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1313)))
	if uint32(bN) < uint32(ib) {
		goto cy
	}
	m.StepsLeft = b - 1
	ih = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	x = ih
r:
	if x == 0 {
		goto cz
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	d4 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x))), uint32(d4))
	ea = x
	eb = d4
	ec = x
	goto cx
cy:
	bO = ac + 1424
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ic = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ad)))
	d0 = bP + 24
	if !(uint32(d0) <= uint32(ic)) {
		m.StepsLeft = b - 1
		ig = Fn3395(m, l0, 1, 42, 16, bO)
		a = m.M
		b = m.StepsLeft
		x = ig
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = d0
	d1 = 1
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO | d1
	id = *(*int32)(unsafe.Add(a, uint32(ac)+1440))
	d2 = id + d1
	*(*int32)(unsafe.Add(a, uint32(ac)+1440)) = d2
	d3 = bP + 8
	if d2 != 200 {
		x = d3
		goto r
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ad)+156))
	*(*int32)(unsafe.Add(a, uint32(ac)+1432)) = ie
	*(*int32)(unsafe.Add(a, uint32(ad)+156)) = bO
	x = d3
	goto r
cz:
	ay = 0
	goto T
cp:
	d5 = 1
	goto cq
cs:
	d8 = d7
	goto ct
cu:
	ay = y
	goto T
cv:
	d9 = d7
	goto cw
cl:
	es = p | -541165879296
	goto cm
}
func Fn9216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, d0, b, d, bj, d1, aD, C, aE, d2, aF, bk, R, bl, d3, bm int32
	var bn, bo, d4, bp, bq, d5, br, d6, aG, bs, bt, d7, bu, d8, d9, aH int32
	var D, aI, ea, aJ, bv, S, bw, eb, bx, by, bz, ec, bA, bB, ed, bC int32
	var ee, aK, bD, bE, ef, bF, eg, bG, aL, bH, bI, eh, ei, ej, bJ, ek int32
	var bK, el, bL, em, en, bM, eo, bN, ep, bO, bP, aM, bQ, bR, eq, er int32
	var es, bS, et, bT, eu, bU, ev, ew, bV, ex, bW, ey, bX, bY, aN, bZ int32
	var b0, ez, eA, eB, b1, eC, b2, eD, b3, eE, eF, b4, eG, b5, eH, b6 int32
	var b7, aO, b8, b9, eI, eJ, eK, ca, eL, cb, eM, cc, eN, eO, cd, eP int32
	var ce, eQ, cf, aP, eR, eS, eT, cg, eU, ch, eV, ci, eW, eX, cj, eY int32
	var ck, eZ, cl, aQ, aR, T, U, e0, e1, cm, e2, cn, e3, co, e4, e5 int32
	var cp, e6, cq, e7, cr, cs, e8, A, V, e9, E, e, ct, W, B, cu int32
	var X, Y, fa, aS, fb, fc, fd, F, cv, G, H, cw, aT, aU, fe, Z int32
	var aV, aa, ff, I, cx, ab, ac, cy, ad, J, ae, aW, cz, af, fg, cA int32
	var fh, aX, fi, fj, cB, fk, cC, fl, cD, fm, fn, cE, fo, cF, fp, cG int32
	var aY, fq, fr, i, j, k, l, n, cH, aZ, cI, ag, fs, cJ, ft, a0 int32
	var fu, fv, cK, fw, cL, fx, cM, fy, fz, cN, fA, cO, fB, cP, a1, fC int32
	var fD, o, p, q, r, s, cQ, a2, cR, ah, fE, cS, a3, fF, fG, cT int32
	var fH, cU, fI, cV, fJ, fK, cW, fL, cX, fM, cY, a4, fN, fO, t, u int32
	var v, w, x, cZ, a5, c0, ai, fP, c1, a6, fQ, fR, c2, fS, c3, fT int32
	var c4, fU, fV, c5, fW, c6, fX, c7, a7, fY, fZ, aj, ak, al, am, an int32
	var c8, a8, c9, ao, f0, da, a9, f1, f2, db, f3, dc, f4, dd, f5, f6 int32
	var de, f7, df, f8, dg, ba, f9, dh, di, f, dj, bb, bc, ga, ap, dk int32
	var aq, gb, ar, dl, gc, dm, dn, as, at, do, dp, dq, dr, au, gd, ds int32
	var dt, av, aw, du, dv, dw, ax, ay, g, K, h, L, ge, bd, dx, gf int32
	var dy, gg, N, dz, dA, dB, dC, dD, dE, dF, dG, dH, az, dI, dJ, dK int32
	var dL, gh, dM, be, bf, bg, O, P, aA, gi, bh, bi, gj, dN, gk, gl int32
	var dO, aB, y, aC, z, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, gm int32
	var dZ int32
	var gn, gp int64
	_, _, _, _, _, _, _, _ = eh, eq, ez, eI, ff, gb, gh, gm
	Q = 0
	d0 = m.G0
	b = d0 - 624
	m.G0 = b
	m.StepsLeft = c - 1
	d = Fn8750(m, l5, l2, Q)
	a = m.M
	c = m.StepsLeft
	bj = 232
	base.MemoryFill(m, b+384, Q, bj)
	base.MemoryFill(m, b+144, Q, bj)
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aD < Q {
		goto L
	}
	C = aD >> 5
M:
	if C <= 0 {
		goto E
	}
	aE = b + 124
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aD&2 != 0 {
		goto N
	}
	aF = d2
O:
	bk = 0
	if C != 1 {
		goto P
	}
	bs = bk
Q:
	bt = 1
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(aF+bs<<(uint(bt)%32)))))
	bu = aE + d7<<24>>22
	d8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = d8 + bt
E:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aH < 0 {
		goto R
	}
	D = aH >> 5
S:
	if D <= 0 {
		goto F
	}
	aI = b - 116
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aH&2 != 0 {
		goto T
	}
	aJ = ea
U:
	bv = 0
	if D != 1 {
		goto V
	}
	bD = bv
W:
	bE = 1
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+bD<<(uint(bE)%32)))))
	bF = aI + ef<<24>>22
	eg = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = eg + bE
F:
	if l4 != 0 {
		goto X
	}
Y:
	if l3 != 2 {
		goto a
	}
	I = l0 + 6
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	ab = cx & 2
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cy = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = base.I32_extend16_s(cx)
	ae = J >> 5
	if J < cy {
		goto Z
	}
	aW = ae
aa:
	if aW <= 0 {
		i = ae
		j = ac
		k = ab
		l = J
		n = ad
		goto d
	}
	if ab != 0 {
		goto ab
	}
	cz = ac
ac:
	af = cy
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(af+cz))))
	if fg != 122 {
		goto ae
	}
	if af == -2 {
		i = ae
		j = ac
		k = ab
		l = J
		n = ad
		goto d
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 7733282
	aX = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7995426
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	m.StepsLeft = c - 1
	Fn9217(m, d, b+80, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if fi&4 == 0 {
		goto e
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cB = fj - 4
	fk = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = fk - 1
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	if cC != 0 {
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cD = fl - 4
	if cD == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, cD)
	a = m.M
	c = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if fm&4 == 0 {
		goto f
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cE = fn - 4
	fo = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = fo - 1
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	if cF != 0 {
		goto f
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cG = fp - 4
	if cG == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, cG)
	a = m.M
	c = m.StepsLeft
f:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = base.I32_extend16_s(aY) >> 5
	j = fq
	k = aY & 2
	l = aY
	n = fr
d:
	cH = 0
	if base.I32_extend16_s(l) < cH {
		goto af
	}
	aZ = i
ag:
	if aZ <= 0 {
		o = i
		p = j
		q = k
		r = l
		s = n
		goto g
	}
	if k != 0 {
		goto ah
	}
	cI = j
ai:
	ag = cH
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(ag+cI))))
	if fs != 79 {
		goto ak
	}
	if ag == -2 {
		o = i
		p = j
		q = k
		r = l
		s = n
		goto g
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 7733282
	a0 = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5177378
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	m.StepsLeft = c - 1
	Fn9217(m, d, b+80, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if fu&4 == 0 {
		goto h
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cK = fv - 4
	fw = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = fw - 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	if cL != 0 {
		goto h
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cM = fx - 4
	if cM == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, cM)
	a = m.M
	c = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if fy&4 == 0 {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cN = fz - 4
	fA = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = fA - 1
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	if cO != 0 {
		goto i
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cP = fB - 4
	if cP == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, cP)
	a = m.M
	c = m.StepsLeft
i:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = base.I32_extend16_s(a1) >> 5
	p = fC
	q = a1 & 2
	r = a1
	s = fD
g:
	cQ = 0
	if base.I32_extend16_s(r) < cQ {
		goto al
	}
	a2 = o
am:
	if a2 <= 0 {
		t = o
		u = p
		v = q
		w = r
		x = s
		goto j
	}
	if q != 0 {
		goto an
	}
	cR = p
ao:
	ah = cQ
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(ah+cR))))
	if fE != 75 {
		goto aq
	}
	if ah == -2 {
		t = o
		u = p
		v = q
		w = r
		x = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 6815778
	a3 = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4915234
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	m.StepsLeft = c - 1
	Fn9217(m, d, b+80, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if fF&4 == 0 {
		goto k
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cT = fG - 4
	fH = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = fH - 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	if cU != 0 {
		goto k
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cV = fI - 4
	if cV == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, cV)
	a = m.M
	c = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if fJ&4 == 0 {
		goto l
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cW = fK - 4
	fL = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = fL - 1
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	if cX != 0 {
		goto l
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cY = fM - 4
	if cY == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, cY)
	a = m.M
	c = m.StepsLeft
l:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = base.I32_extend16_s(a4) >> 5
	u = fN
	v = a4 & 2
	w = a4
	x = fO
j:
	cZ = 0
	if base.I32_extend16_s(w) < cZ {
		goto ar
	}
	a5 = t
as:
	if a5 <= 0 {
		aj = t
		ak = u
		al = v
		am = w
		an = x
		goto m
	}
	if v != 0 {
		goto at
	}
	c0 = u
au:
	ai = cZ
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(ai+c0))))
	if fP != 107 {
		goto aw
	}
	if ai == -2 {
		aj = t
		ak = u
		al = v
		am = w
		an = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 4718626
	a6 = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7012386
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	m.StepsLeft = c - 1
	Fn9217(m, d, b+80, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if fQ&4 == 0 {
		goto n
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c2 = fR - 4
	fS = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = fS - 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	if c3 != 0 {
		goto n
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c4 = fT - 4
	if c4 == 25542640 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn1062(m, c4)
	a = m.M
	c = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if fU&4 == 0 {
		goto o
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c5 = fV - 4
	fW = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = fW - 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	if c6 != 0 {
		goto o
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c7 = fX - 4
	if c7 == 25542640 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, c7)
	a = m.M
	c = m.StepsLeft
o:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = base.I32_extend16_s(a7) >> 5
	ak = fY
	al = a7 & 2
	am = a7
	an = fZ
m:
	c8 = 0
	if base.I32_extend16_s(am) < c8 {
		goto ax
	}
	a8 = aj
ay:
	if a8 <= 0 {
		goto a
	}
	if al != 0 {
		goto az
	}
	c9 = ak
aA:
	ao = c8
aB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(c9+ao))))
	if f0 != 98 {
		goto aC
	}
	if ao == -2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 6357026
	a9 = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6422562
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	m.StepsLeft = c - 1
	Fn9217(m, d, b+80, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if f1&4 == 0 {
		goto p
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	db = f2 - 4
	f3 = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = f3 - 1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	if dc != 0 {
		goto p
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dd = f4 - 4
	if dd == 25542640 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, dd)
	a = m.M
	c = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if f5&4 == 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	de = f6 - 4
	f7 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = f7 - 1
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	if df != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dg = f8 - 4
	if dg == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, dg)
	a = m.M
	c = m.StepsLeft
a:
	ba = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	di = base.I32_extend16_s(dh)
	if di < ba {
		goto aD
	}
	f = di >> 5
aE:
	dj = 0
	if dj < f {
		goto aF
	}
	bb = dj
aG:
	bc = d + 6
	ga = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dh&2 != 0 {
		goto aH
	}
	ap = ga
aI:
	dk = ap + f>>31&f<<1
	aq = 0
	gb = base.B2i32(f <= aq)
	if f <= aq {
		as = aq
		goto G
	}
	ar = dk
	dl = bb << 1
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if gc == 97 {
		as = ar
		goto G
	}
	dm = 2
	dn = dl - dm
	if dn != 0 {
		ar = ar + dm
		dl = dn
		goto aJ
	}
	as = 0
G:
	at = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if at != 0 {
		goto aK
	}
	do = 1
aL:
	if as-ap != -2 {
		goto aM
	}
	dp = at
aN:
	if as != 0 {
		goto aO
	}
	dq = at
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dq
	if f <= aq {
		av = ba
		goto H
	}
	dr = bb << 1
	au = dk
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if gd == 98 {
		goto aR
	}
	ds = 2
	dt = dr - ds
	if dt != 0 {
		dr = dt
		au = au + ds
		goto aQ
	}
	av = ba
H:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aw != 0 {
		goto aS
	}
	du = 1
aT:
	if av-ap != -2 {
		goto aU
	}
	dv = aw
aV:
	if av != 0 {
		goto aW
	}
	dw = aw
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dw
	if f <= 0 {
		goto b
	}
	ax = 0
	ay = ax
	g = ax
	K = f
	h = ax
	L = ax
aY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if bd < 0 {
		goto aZ
	}
	dx = bd >> 5
a0:
	if uint32(h) < uint32(dx) {
		goto a1
	}
	N = 65535
a2:
	dz = 65535
	dA = N & dz
	dB = g & dz
	dC = 0
	if base.B2i32(dA == dB)|base.B2i32(L <= dC) == dC {
		goto a3
	}
	bg = K
	O = h
	P = L
a4:
	if dA == 39 {
		goto a5
	}
	if ay&255 != 0 {
		aB = 1
		y = g
		aC = O
		z = P
		goto q
	}
	gl = base.B2i32(uint32((N&65503-65)&65535) < 26)
	if uint32((N&65503-65)&65535) < 26 {
		goto a6
	}
	dO = g
a7:
	aB = 0
	y = dO
	aC = O
	z = gl + P
q:
	dP = aC + 1
	if dP < bg {
		ay = aB
		g = y
		K = bg
		h = dP
		L = z
		goto aY
	}
	if z <= 0 {
		goto b
	}
	if y&65535 == 76 {
		goto a8
	}
	dQ = y
a9:
	dR = dQ&65535<<2 - 260
	dS = *(*int32)(unsafe.Add(a, uint32(dR+(b+144))))
	if dS != z {
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b+384+dR)))
	if dT <= dS {
		goto b
	}
	dU = 1
	dV = dT - z
	if dV <= dU {
		goto ba
	}
	dW = dV
bb:
	dX = dW
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(y)
	dY = 1
	m.StepsLeft = c - 1
	gm = Fn8749(m, d, b+80, 0, dY)
	a = m.M
	c = m.StepsLeft
	dZ = dX - dY
	if dZ != 0 {
		dX = dZ
		goto bc
	}
b:
	m.G0 = b + 624
	m.StepsLeft = c
	return
L:
	C = d1
	goto M
N:
	aF = l0 + 6
	goto O
P:
	R = aF
	bl = bk
bd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	bm = 24
	bn = 22
	bo = aE + d3<<(uint(bm)%32)>>(uint(bn)%32)
	d4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = d4 + bp
	bq = 2
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(R+bq))))
	br = aE + d5<<(uint(bm)%32)>>(uint(bn)%32)
	d6 = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = d6 + bp
	aG = bl + bq
	if C&2147483646 != aG {
		R = R + 4
		bl = aG
		goto bd
	}
	if C&1 == 0 {
		goto E
	}
	bs = aG
	goto Q
R:
	D = d9
	goto S
T:
	aJ = l1 + 6
	goto U
V:
	S = aJ
	bw = bv
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	bx = 24
	by = 22
	bz = aI + eb<<(uint(bx)%32)>>(uint(by)%32)
	ec = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ec + bA
	bB = 2
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(S+bB))))
	bC = aI + ed<<(uint(bx)%32)>>(uint(by)%32)
	ee = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ee + bA
	aK = bw + bB
	if D&2147483646 != aK {
		S = S + 4
		bw = aK
		goto be
	}
	if D&1 == 0 {
		goto F
	}
	bD = aK
	goto W
X:
	bG = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(bG)
	aL = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	bH = b + 80
	bI = 0
	m.StepsLeft = c - 1
	eh = Fn8749(m, bH, 25867628, bI, -1)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	m.StepsLeft = c - 1
	Fn9217(m, d, bH, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ei&4 == bI {
		goto r
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bJ = ej - 4
	ek = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = ek - 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	if bK != 0 {
		goto r
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bL = el - 4
	if bL == 25542640 {
		goto r
	}
	m.StepsLeft = c - 1
	Fn1062(m, bL)
	a = m.M
	c = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if em&4 == 0 {
		goto s
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bM = en - 4
	eo = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = eo - 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bO = ep - 4
	if bO == 25542640 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn1062(m, bO)
	a = m.M
	c = m.StepsLeft
s:
	bP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(bP)
	aM = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	bQ = b + 80
	bR = 0
	m.StepsLeft = c - 1
	eq = Fn8749(m, bQ, 25867634, bR, -1)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	m.StepsLeft = c - 1
	Fn9217(m, d, bQ, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if er&4 == bR {
		goto t
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bS = es - 4
	et = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = et - 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	if bT != 0 {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bU = eu - 4
	if bU == 25542640 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn1062(m, bU)
	a = m.M
	c = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if ev&4 == 0 {
		goto u
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bV = ew - 4
	ex = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = ex - 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	if bW != 0 {
		goto u
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bX = ey - 4
	if bX == 25542640 {
		goto u
	}
	m.StepsLeft = c - 1
	Fn1062(m, bX)
	a = m.M
	c = m.StepsLeft
u:
	bY = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(bY)
	aN = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	bZ = b + 80
	b0 = 0
	m.StepsLeft = c - 1
	ez = Fn8749(m, bZ, 25867640, b0, -1)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bY)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	m.StepsLeft = c - 1
	Fn9217(m, d, bZ, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if eA&4 == b0 {
		goto v
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b1 = eB - 4
	eC = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = eC - 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	if b2 != 0 {
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b3 = eD - 4
	if b3 == 25542640 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn1062(m, b3)
	a = m.M
	c = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if eE&4 == 0 {
		goto w
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b4 = eF - 4
	eG = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = eG - 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	if b5 != 0 {
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = eH - 4
	if b6 == 25542640 {
		goto w
	}
	m.StepsLeft = c - 1
	Fn1062(m, b6)
	a = m.M
	c = m.StepsLeft
w:
	b7 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(b7)
	aO = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	b8 = b + 80
	b9 = 0
	m.StepsLeft = c - 1
	eI = Fn8749(m, b8, 25867646, b9, -1)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(b7)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	m.StepsLeft = c - 1
	Fn9217(m, d, b8, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if eJ&4 == b9 {
		goto x
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ca = eK - 4
	eL = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = eL - 1
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	if cb != 0 {
		goto x
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cc = eM - 4
	if cc == 25542640 {
		goto x
	}
	m.StepsLeft = c - 1
	Fn1062(m, cc)
	a = m.M
	c = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if eN&4 == 0 {
		goto y
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cd = eO - 4
	eP = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = eP - 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	if ce != 0 {
		goto y
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cf = eQ - 4
	if cf == 25542640 {
		goto y
	}
	m.StepsLeft = c - 1
	Fn1062(m, cf)
	a = m.M
	c = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 6357026
	aP = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	eR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(eR)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	m.StepsLeft = c - 1
	Fn9217(m, d, b+80, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if eS&4 == 0 {
		goto z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cg = eT - 4
	eU = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = eU - 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	if ch != 0 {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ci = eV - 4
	if ci == 25542640 {
		goto z
	}
	m.StepsLeft = c - 1
	Fn1062(m, ci)
	a = m.M
	c = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if eW&4 == 0 {
		goto A
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cj = eX - 4
	eY = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = eY - 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	if ck != 0 {
		goto A
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cl = eZ - 4
	if cl == 25542640 {
		goto A
	}
	m.StepsLeft = c - 1
	Fn1062(m, cl)
	a = m.M
	c = m.StepsLeft
A:
	aQ = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8629912
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(aQ)
	aR = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	gn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gn
	m.StepsLeft = c - 1
	T = Fn8758(m, b+80, b+8)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 8629913
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	gp = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b))) = gp
	m.StepsLeft = c - 1
	U = Fn8758(m, b+16, b)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9217(m, d, T, U)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U))) = aR
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if e0&4 == 0 {
		goto B
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	cm = e1 - 4
	e2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = e2 - 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	if cn != 0 {
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	co = e3 - 4
	if co == 25542640 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn1062(m, co)
	a = m.M
	c = m.StepsLeft
B:
	*(*int32)(unsafe.Add(a, uint32(T))) = 25837860
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if e4&4 == 0 {
		goto C
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	cp = e5 - 4
	e6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = e6 - 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	if cq != 0 {
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	cr = e7 - 4
	if cr == 25542640 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn1062(m, cr)
	a = m.M
	c = m.StepsLeft
C:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if cs&1 != 0 {
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = base.I32_extend16_s(cs)
	if A < 0 {
		goto bf
	}
	V = A >> 5
bg:
	if V <= 0 {
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A&2 != 0 {
		goto bh
	}
	E = e9
bi:
	e = V
bj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ct = 1
	W = e - ct
	B = int32(*(*uint16)(unsafe.Add(a, uint32(E+W<<(uint(ct)%32)))))
	if B&64512 == 56320 {
		goto bk
	}
	if B == 32 {
		aS = W
		goto bl
	}
	X = B
	Y = W
D:
	m.StepsLeft = c - 1
	fa = Fn8558(m, X)
	a = m.M
	c = m.StepsLeft
	if fa == 0 {
		goto bm
	}
	aS = Y
bl:
	if 0 < aS {
		e = aS
		goto bj
	}
	fb = A & 30
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(fb)
bn:
	goto Y
c:
	goto bn
bf:
	V = e8
	goto bg
bh:
	E = d + 6
	goto bi
bm:
	if V <= e {
		goto I
	}
	if uint32(e) <= 1023 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	fd = A | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(fd)
I:
	F = 0
bp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cv = 1
	G = F + cv
	H = int32(*(*uint16)(unsafe.Add(a, uint32(E+F<<(uint(cv)%32)))))
	if base.B2i32(G == e)|base.B2i32(H&64512 != 55296) == 0 {
		goto bq
	}
	if H == 32 {
		Z = G
		goto br
	}
	aT = H
	aU = G
J:
	m.StepsLeft = c - 1
	fe = Fn8558(m, aT)
	a = m.M
	c = m.StepsLeft
	if fe == 0 {
		aV = F
		goto bs
	}
	Z = aU
br:
	if Z < e {
		F = Z
		goto bp
	}
	aV = Z
bs:
	if aV <= 0 {
		goto c
	}
	aa = 0
	m.StepsLeft = c - 1
	ff = Fn8759(m, d, aa, aV, aa, aa, aa)
	a = m.M
	c = m.StepsLeft
	goto c
bk:
	if e == 1 {
		goto bt
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(E-4+e<<1))))
	if cu&64512 != 55296 {
		X = B
		Y = W
		goto D
	}
	X = B + cu<<10 - 56613888
	Y = e - 2
	goto D
bt:
	X = B
	Y = 0
	goto D
bo:
	fc = A&30 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(fc)
	goto I
bq:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(E+G<<1))))
	if cw&64512 != 56320 {
		aT = H
		aU = G
		goto J
	}
	aT = H<<10 + cw - 56613888
	aU = F + 2
	goto J
Z:
	aW = ad
	goto aa
ab:
	cz = I
	goto ac
ae:
	cA = af + 2
	if aW<<1 != cA {
		af = cA
		goto ad
	}
	i = ae
	j = ac
	k = ab
	l = J
	n = ad
	goto d
af:
	aZ = n
	goto ag
ah:
	cI = I
	goto ai
ak:
	cJ = ag + 2
	if aZ<<1 != cJ {
		ag = cJ
		goto aj
	}
	o = i
	p = j
	q = k
	r = l
	s = n
	goto g
al:
	a2 = s
	goto am
an:
	cR = I
	goto ao
aq:
	cS = ah + 2
	if a2<<1 != cS {
		ah = cS
		goto ap
	}
	t = o
	u = p
	v = q
	w = r
	x = s
	goto j
ar:
	a5 = x
	goto as
at:
	c0 = I
	goto au
aw:
	c1 = ai + 2
	if a5<<1 != c1 {
		ai = c1
		goto av
	}
	aj = t
	ak = u
	al = v
	am = w
	an = x
	goto m
ax:
	a8 = an
	goto ay
az:
	c9 = I
	goto aA
aC:
	da = ao + 2
	if a8<<1 != da {
		ao = da
		goto aB
	}
	goto a
aD:
	f = f9
	goto aE
aF:
	bb = f
	goto aG
aH:
	ap = bc
	goto aI
aK:
	do = at
	goto aL
aM:
	dp = do
	goto aN
aO:
	dq = dp
	goto aP
aR:
	av = au
	goto H
aS:
	du = aw
	goto aT
aU:
	dv = du
	goto aV
aW:
	dw = dv
	goto aX
aZ:
	dx = ge
	goto a0
a1:
	gf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bd&2 != 0 {
		goto bu
	}
	dy = gf
bv:
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1+dy))))
	N = gg
	goto a2
bu:
	dy = bc
	goto bv
a3:
	if dB == 76 {
		goto bw
	}
	dD = g
bx:
	dE = dD&65535<<2 - 260
	dF = *(*int32)(unsafe.Add(a, uint32(dE+(b+144))))
	if dF != L {
		be = K
		bf = h
		goto K
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b+384+dE)))
	if dG <= dF {
		be = K
		bf = h
		goto K
	}
	dH = 1
	az = dG - L
	if az <= dH {
		goto by
	}
	dI = az
bz:
	dJ = dI
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(g)
	dK = 0
	dL = 1
	m.StepsLeft = c - 1
	gh = Fn8759(m, d, h, dK, b+80, dK, dL)
	a = m.M
	c = m.StepsLeft
	dM = dJ - dL
	if dM != 0 {
		dJ = dM
		goto bA
	}
	be = az + K
	bf = az + h
K:
	bg = be
	O = bf
	P = 0
	goto a4
bw:
	dD = 77
	goto bx
by:
	dI = dH
	goto bz
a5:
	aA = O + 1
	gi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bh = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if bh < 0 {
		goto bB
	}
	bi = bh >> 5
bC:
	if base.B2i32(bi <= aA)|base.B2i32(uint32(bi) <= uint32(aA)) != 0 {
		goto bD
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bh&2 != 0 {
		goto bE
	}
	dN = gj
bF:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1+dN))))
	if gk == 39 {
		aB = ay
		y = g
		aC = aA
		z = P
		goto q
	}
bD:
	aB = base.B2i32(ay&255 == 0)
	y = g
	aC = O
	z = P
	goto q
bB:
	bi = gi
	goto bC
bE:
	dN = bc
	goto bF
a6:
	dO = N
	goto a7
a8:
	dQ = 77
	goto a9
ba:
	dW = dU
	goto bb
}
func Fn10809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cN, fG, b, fH, aU, cO, aV, aW, aX, ag, cP, aY, aZ, fI, fJ, ah int32
	var a0, k, fK, cQ, D, cR, a1, fL, fM, ai, fN, a2, fO, fP, E, l int32
	var cS, a3, cT, fQ, cU, fR, fS, cV, fT, fU, F, G, fV, w, cW, H int32
	var cX, a4, fW, fX, aj, fY, a5, fZ, f0, I, g, cY, a6, cZ, f1, c0 int32
	var f2, f3, c1, a7, c2, a8, a9, ba, ak, c3, bb, bc, c4, f4, f5, J int32
	var al, bd, c5, f6, f7, be, c6, bf, bg, bh, am, c7, bi, bj, c8, f8 int32
	var f9, K, an, bk, c9, ga, gb, bl, da, bm, bn, bo, ao, db, bp, bq int32
	var dc, gc, gd, L, ap, br, dd, ge, gf, bs, de, bt, bu, bv, aq, df int32
	var bw, bx, dg, gg, gh, N, ar, by, dh, gi, gj, bz, di, bA, bB, bC int32
	var as, dj, bD, bE, dk, gk, gl, O, at, bF, dl, gm, gn, P, dm, n int32
	var gp, gq, dn, gr, do, gs, dp, gt, dq, gu, bG, gv, dr, Q, ds, o int32
	var gw, gx, dt, gy, du, gz, dv, gA, dw, gB, bH, gC, dx, R, dy, p int32
	var gD, gE, dz, gF, dA, gG, dB, gH, dC, gI, bI, gJ, dD, S, dE, q int32
	var gK, gL, dF, gM, dG, gN, dH, gO, dI, gP, bJ, gQ, dJ, T, dK, r int32
	var gR, gS, dL, gT, dM, gU, dN, gV, dO, gW, bK, gX, dP, dQ, gY, au int32
	var gZ, g0, g1, g2, e, g3, x, y, dR, dS, bL, dT, dU, g4, g5, dV int32
	var g6, d, dW, g7, dX, g8, U, bM, dY, bN, dZ, d0, d1, bO, g9, bP int32
	var ha, hb, V, W, hc, d2, bQ, d3, hd, d4, s, bR, bS, d5, d6, bT int32
	var bU, he, bV, av, d7, d8, aw, d9, ax, hf, ea, bW, bX, eb, ay, hg int32
	var ec, bY, ed, hh, hi, hj, bZ, h, b0, ee, b1, hk, z, hl, hm, i int32
	var az, X, ef, hn, aA, eg, ho, hp, eh, hq, ei, ej, b2, aB, hr, ek int32
	var el, em, en, eo, aC, aD, ep, aE, hs, eq, aF, ht, er, b3, es, hu int32
	var hv, et, eu, ev, hw, b4, ew, b5, ex, hx, ey, f, hy, j, ez, hz int32
	var A, b6, aG, B, b7, b8, b9, hA, hB, eA, eB, ca, cb, cc, hC, hD int32
	var eC, eD, cd, ce, eE, hE, hF, hG, hH, hI, cf, eF, hJ, eG, cg, eH int32
	var ch, hK, hL, hM, eI, hN, hO, hP, C, eJ, Y, ci, eK, cj, eL, eM int32
	var eN, ck, eO, hQ, hR, hS, hT, eP, hU, hV, eQ, hW, Z, aa, hX, eR int32
	var cl, eS, hY, eT, t, cm, cn, eU, eV, co, cp, hZ, cq, aH, eW, eX int32
	var aI, eY, aJ, h0, eZ, cr, cs, e0, aK, h1, e1, ct, e2, h2, h3, ab int32
	var ac, h4, e3, cu, e4, h5, e5, u, cv, cw, e6, e7, cx, cy, h6, cz int32
	var aL, e8, e9, aM, fa, aN, h7, fb, cA, cB, fc, aO, h8, fd, cC, fe int32
	var h9, ad, ae, ia, ff, cD, fg, ib, fh, v, cE, cF, fi, fj, cG, cH int32
	var ic, cI, aP, fk, fl, aQ, fm, aR, id, fn, cJ, cK, fo, aS, ie, fp int32
	var cL, fq, ig, aT, ih, ii, fr, ij, fs, ik, ft, il, im, fu, in, fv int32
	var io, fw, ip, iq, fx, ir, fy, is, fz, it, iu, fA, iv, fB, iw, fC int32
	var ix, iy, fD, iz, fE, iA, fF int32
	var af, iB, iC, iD, iE, iF, cM, iG int64
	cN = 0
	fG = m.G0
	b = fG - 528
	m.G0 = b
	fH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cN < fH {
		goto g
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if base.B2i32(aU == 0)|base.B2i32(aU != cO) != 0 {
		aY = aU
		aZ = cO
		goto A
	}
	aV = l1 + 1
	aW = 8433784
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if ag == 0 {
		aY = ag
		aZ = aX
		goto A
	}
	cP = 1
	if ag == aX {
		aV = aV + cP
		aW = aW + cP
		goto ag
	}
	aY = ag
	aZ = aX
A:
	if aY-aZ != 0 {
		goto ah
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l2)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+44))
	m.StepsLeft = c - 1
	m.T0[fJ].(func(*base.Module, int32, int32, int32))(m, b+504, l2, l4)
	a = m.M
	c = m.StepsLeft
	ah = b + 109
	a0 = b + 53
	k = cN
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if fK <= k {
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if cQ != 0 {
		goto aj
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+508))
	a2 = *(*int32)(unsafe.Add(a, uint32(fN+k<<2)))
	if 0 <= a2 {
		goto ak
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	E = ai
	l = fP + a2&2147483647
h:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if cS != 0 {
		goto al
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+516))
	fS = *(*int32)(unsafe.Add(a, uint32(fR+k<<2)))
	cV = fS
am:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = cV
	fT = *(*int32)(unsafe.Add(a, uint32(l2)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
	m.StepsLeft = c - 1
	m.T0[fU].(func(*base.Module, int32, int32, int32))(m, b+480, l2, l4)
	a = m.M
	c = m.StepsLeft
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+420)) = uint16(F)
	G = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = G
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = af
	*(*uint16)(unsafe.Add(a, uint32(b)+356)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = af
	*(*uint16)(unsafe.Add(a, uint32(b)+292)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = af
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = af
	*(*uint16)(unsafe.Add(a, uint32(b)+164)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = af
	fV = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if 0 < fV {
		goto an
	}
ao:
	au = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if au < gZ {
		aT = au
		goto i
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+420)))
	if g0&1 == 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	aT = au
i:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25837860
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	if ih&4 == 0 {
		goto j
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fr = ii - 4
	ij = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = ij - 1
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	if fs != 0 {
		goto j
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ft = ik - 4
	if ft == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, ft)
	a = m.M
	c = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 25837860
	il = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	if il&4 == 0 {
		goto k
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+240))
	fu = im - 4
	in = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = in - 1
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv
	if fv != 0 {
		goto k
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+240))
	fw = io - 4
	if fw == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, fw)
	a = m.M
	c = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 25837860
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(b)+292)))
	if ip&4 == 0 {
		goto l
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+304))
	fx = iq - 4
	ir = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = ir - 1
	*(*int32)(unsafe.Add(a, uint32(fx))) = fy
	if fy != 0 {
		goto l
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+304))
	fz = is - 4
	if fz == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, fz)
	a = m.M
	c = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 25837860
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b)+356)))
	if it&4 == 0 {
		goto m
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+368))
	fA = iu - 4
	iv = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = iv - 1
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	if fB != 0 {
		goto m
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+368))
	fC = iw - 4
	if fC == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, fC)
	a = m.M
	c = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 25837860
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(b)+420)))
	if ix&4 == 0 {
		goto n
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+432))
	fD = iy - 4
	iz = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = iz - 1
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	if fE != 0 {
		goto n
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+432))
	fF = iA - 4
	if fF == 25542640 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn1062(m, fF)
	a = m.M
	c = m.StepsLeft
n:
	if aT != 0 {
		k = k + 1
		goto ai
	}
g:
	m.G0 = b + 528
	m.StepsLeft = c
	return
ah:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto g
aj:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(D)+20))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(cQ+k<<1))))
	if !(a1 < cR) {
		fM = *(*int32)(unsafe.Add(a, uint32(D)+12))
		E = D
		l = fM + a1 - cR
		goto h
	}
	fL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = D
	l = fL + a1
	goto h
ak:
	fO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	E = ai
	l = fO + a2
	goto h
al:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(cS+k<<1))))
	cT = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if cT <= a3 {
		goto ar
	}
	cU = a3
as:
	cV = cU | 1610612736
	goto am
ar:
	fQ = *(*int32)(unsafe.Add(a, uint32(E)+28))
	cU = fQ + (a3 - cT)
	goto as
an:
	w = 0
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if cW != 0 {
		goto au
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+484))
	a5 = *(*int32)(unsafe.Add(a, uint32(fY+w<<2)))
	if 0 <= a5 {
		goto av
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	I = aj
	g = f0 + a5&2147483647
o:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if cY != 0 {
		goto aw
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+w<<2)))
	c1 = f3
ax:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if base.B2i32(a7 == 0)|base.B2i32(a7 != c2) != 0 {
		bb = a7
		bc = c2
		goto B
	}
	a8 = g + 1
	a9 = 8424572
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if ak == 0 {
		bb = ak
		bc = ba
		goto B
	}
	c3 = 1
	if ak == ba {
		a8 = a8 + c3
		a9 = a9 + c3
		goto ay
	}
	bb = ak
	bc = ba
B:
	if bb-bc == 0 {
		goto az
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if base.B2i32(be == 0)|base.B2i32(be != c6) != 0 {
		bi = be
		bj = c6
		goto C
	}
	bf = g + 1
	bg = 8454029
aA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if am == 0 {
		bi = am
		bj = bh
		goto C
	}
	c7 = 1
	if am == bh {
		bf = bf + c7
		bg = bg + c7
		goto aA
	}
	bi = am
	bj = bh
C:
	if bi-bj == 0 {
		goto aB
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	da = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if base.B2i32(bl == 0)|base.B2i32(bl != da) != 0 {
		bp = bl
		bq = da
		goto D
	}
	bm = g + 1
	bn = 8423673
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if ao == 0 {
		bp = ao
		bq = bo
		goto D
	}
	db = 1
	if ao == bo {
		bm = bm + db
		bn = bn + db
		goto aC
	}
	bp = ao
	bq = bo
D:
	if bp-bq == 0 {
		goto aD
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	de = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if base.B2i32(bs == 0)|base.B2i32(bs != de) != 0 {
		bw = bs
		bx = de
		goto E
	}
	bt = g + 1
	bu = 8483020
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if aq == 0 {
		bw = aq
		bx = bv
		goto E
	}
	df = 1
	if aq == bv {
		bt = bt + df
		bu = bu + df
		goto aE
	}
	bw = aq
	bx = bv
E:
	if bw-bx == 0 {
		goto aF
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	di = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if base.B2i32(bz == 0)|base.B2i32(bz != di) != 0 {
		bD = bz
		bE = di
		goto F
	}
	bA = g + 1
	bB = 8441412
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if as == 0 {
		bD = as
		bE = bC
		goto F
	}
	dj = 1
	if as == bC {
		bA = bA + dj
		bB = bB + dj
		goto aG
	}
	bD = as
	bE = bC
F:
	if bD-bE != 0 {
		goto a
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dk
	gk = *(*int32)(unsafe.Add(a, uint32(l2)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+16))
	m.StepsLeft = c - 1
	O = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	c = m.StepsLeft
	if O == dk {
		goto aH
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if -1 <= at {
		goto aI
	}
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+106)) = 0
	n = 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	if gp&4 == 0 {
		goto p
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	dn = gq - 4
	gr = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = gr - 1
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	if do != 0 {
		goto p
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+176))
	dp = gs - 4
	if dp == 25542640 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, dp)
	a = m.M
	c = m.StepsLeft
p:
	*(*uint16)(unsafe.Add(a, uint32(b)+164)) = uint16(n)
	if n&2 == 0 {
		goto aK
	}
	dq = base.I32_extend16_s(n) >> 5 << 1
	if dq != 0 {
		goto aL
	}
aM:
	if n&4 == 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+110))
	bG = gu - 4
	gv = *(*int32)(unsafe.Add(a, uint32(bG)))
	dr = gv - 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = dr
	if dr != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bG)
	a = m.M
	c = m.StepsLeft
a:
	dQ = w + 1
	gY = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if dQ < gY {
		w = dQ
		goto at
	}
	goto ao
au:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(H)+20))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(cW+w<<1))))
	if !(a4 < cX) {
		fX = *(*int32)(unsafe.Add(a, uint32(H)+12))
		I = H
		g = fX + a4 - cX
		goto o
	}
	fW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = H
	g = fW + a4
	goto o
av:
	fZ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	I = aj
	g = fZ + a5
	goto o
aw:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(cY+w<<1))))
	cZ = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if cZ <= a6 {
		goto aN
	}
	c0 = a6
aO:
	c1 = c0 | 1610612736
	goto ax
aN:
	f1 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	c0 = f1 + (a6 - cZ)
	goto aO
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+420)))
	if gR&4 == 0 {
		goto r
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+432))
	dL = gS - 4
	gT = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = gT - 1
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	if dM != 0 {
		goto r
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+432))
	dN = gU - 4
	if dN == 25542640 {
		goto r
	}
	m.StepsLeft = c - 1
	Fn1062(m, dN)
	a = m.M
	c = m.StepsLeft
r:
	*(*uint16)(unsafe.Add(a, uint32(b)+420)) = uint16(r)
	if r&2 == 0 {
		goto aP
	}
	dO = base.I32_extend16_s(r) >> 5 << 1
	if dO != 0 {
		goto aQ
	}
aR:
	if r&4 == 0 {
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+110))
	bK = gW - 4
	gX = *(*int32)(unsafe.Add(a, uint32(bK)))
	dP = gX - 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = dP
	if dP != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bK)
	a = m.M
	c = m.StepsLeft
	goto a
H:
	if T <= 1023 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+102)) = T
	dK = 65512
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+106)) = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+110)) = J
	r = dK
	goto q
az:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c4
	f4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+16))
	m.StepsLeft = c - 1
	J = m.T0[f5].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	c = m.StepsLeft
	if J == c4 {
		goto aU
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if -1 <= al {
		goto aV
	}
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+106)) = 0
	r = 1
	goto q
aU:
	r = 2
	goto q
aV:
	if al == -1 {
		goto aX
	}
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(J+al<<1))))
	if f7 == 0 {
		T = al
		goto H
	}
	goto aW
aX:
	bd = 0
aY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c5 = bd + 2
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(bd+J))))
	if f6 != 0 {
		bd = c5
		goto aY
	}
	T = (c5 - 2) >> 1
	goto H
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+356)))
	if gK&4 == 0 {
		goto t
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+368))
	dF = gL - 4
	gM = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = gM - 1
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	if dG != 0 {
		goto t
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+368))
	dH = gN - 4
	if dH == 25542640 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn1062(m, dH)
	a = m.M
	c = m.StepsLeft
t:
	*(*uint16)(unsafe.Add(a, uint32(b)+356)) = uint16(q)
	if q&2 == 0 {
		goto aZ
	}
	dI = base.I32_extend16_s(q) >> 5 << 1
	if dI != 0 {
		goto a0
	}
a1:
	if q&4 == 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+110))
	bJ = gP - 4
	gQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dJ = gQ - 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dJ
	if dJ != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bJ)
	a = m.M
	c = m.StepsLeft
	goto a
I:
	if S <= 1023 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+102)) = S
	dE = 65512
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+106)) = S + 1
	*(*int32)(unsafe.Add(a, uint32(b)+110)) = K
	q = dE
	goto s
aB:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c8
	f8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+16))
	m.StepsLeft = c - 1
	K = m.T0[f9].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	c = m.StepsLeft
	if K == c8 {
		goto a4
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if -1 <= an {
		goto a5
	}
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+106)) = 0
	q = 1
	goto s
a4:
	q = 2
	goto s
a5:
	if an == -1 {
		goto a7
	}
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(K+an<<1))))
	if gb == 0 {
		S = an
		goto I
	}
	goto a6
a7:
	bk = 0
a8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c9 = bk + 2
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(bk+K))))
	if ga != 0 {
		bk = c9
		goto a8
	}
	S = (c9 - 2) >> 1
	goto I
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+292)))
	if gD&4 == 0 {
		goto v
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+304))
	dz = gE - 4
	gF = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = gF - 1
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	if dA != 0 {
		goto v
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+304))
	dB = gG - 4
	if dB == 25542640 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn1062(m, dB)
	a = m.M
	c = m.StepsLeft
v:
	*(*uint16)(unsafe.Add(a, uint32(b)+292)) = uint16(p)
	if p&2 == 0 {
		goto a9
	}
	dC = base.I32_extend16_s(p) >> 5 << 1
	if dC != 0 {
		goto ba
	}
bb:
	if p&4 == 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+110))
	bI = gI - 4
	gJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	dD = gJ - 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = dD
	if dD != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bI)
	a = m.M
	c = m.StepsLeft
	goto a
J:
	if R <= 1023 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+102)) = R
	dy = 65512
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+106)) = R + 1
	*(*int32)(unsafe.Add(a, uint32(b)+110)) = L
	p = dy
	goto u
aD:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc
	gc = *(*int32)(unsafe.Add(a, uint32(l2)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+16))
	m.StepsLeft = c - 1
	L = m.T0[gd].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	c = m.StepsLeft
	if L == dc {
		goto be
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if -1 <= ap {
		goto bf
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+106)) = 0
	p = 1
	goto u
be:
	p = 2
	goto u
bf:
	if ap == -1 {
		goto bh
	}
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(L+ap<<1))))
	if gf == 0 {
		R = ap
		goto J
	}
	goto bg
bh:
	br = 0
bi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dd = br + 2
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(br+L))))
	if ge != 0 {
		br = dd
		goto bi
	}
	R = (dd - 2) >> 1
	goto J
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	if gw&4 == 0 {
		goto x
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dt = gx - 4
	gy = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = gy - 1
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	if du != 0 {
		goto x
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dv = gz - 4
	if dv == 25542640 {
		goto x
	}
	m.StepsLeft = c - 1
	Fn1062(m, dv)
	a = m.M
	c = m.StepsLeft
x:
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(o)
	if o&2 == 0 {
		goto bj
	}
	dw = base.I32_extend16_s(o) >> 5 << 1
	if dw != 0 {
		goto bk
	}
bl:
	if o&4 == 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+110))
	bH = gB - 4
	gC = *(*int32)(unsafe.Add(a, uint32(bH)))
	dx = gC - 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = dx
	if dx != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bH)
	a = m.M
	c = m.StepsLeft
	goto a
K:
	if Q <= 1023 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+102)) = Q
	ds = 65512
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+106)) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+110)) = N
	o = ds
	goto w
aF:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dg
	gg = *(*int32)(unsafe.Add(a, uint32(l2)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+16))
	m.StepsLeft = c - 1
	N = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	c = m.StepsLeft
	if N == dg {
		goto bo
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if -1 <= ar {
		goto bp
	}
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+106)) = 0
	o = 1
	goto w
bo:
	o = 2
	goto w
bp:
	if ar == -1 {
		goto br
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(N+ar<<1))))
	if gj == 0 {
		Q = ar
		goto K
	}
	goto bq
br:
	by = 0
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dh = by + 2
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(by+N))))
	if gi != 0 {
		by = dh
		goto bs
	}
	Q = (dh - 2) >> 1
	goto K
aH:
	n = 2
	goto G
L:
	if P <= 1023 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+102)) = P
	dm = 65512
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+106)) = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+110)) = O
	n = dm
	goto G
aI:
	if at == -1 {
		goto bv
	}
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(O+at<<1))))
	if gn == 0 {
		P = at
		goto L
	}
	goto aJ
bv:
	bF = 0
bw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dl = bF + 2
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(bF+O))))
	if gm != 0 {
		bF = dl
		goto bw
	}
	P = (dl - 2) >> 1
	goto L
bt:
	dm = P<<5 | 8
	goto bu
aK:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+106))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = iB
	if 0 <= base.I32_extend16_s(n) {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+102))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gt
	goto a
aL:
	base.MemoryCopy(m, b+166, b+100, dq)
	goto aM
bm:
	ds = Q<<5 | 8
	goto bn
bj:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+106))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = iC
	if 0 <= base.I32_extend16_s(o) {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+102))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gA
	goto a
bk:
	base.MemoryCopy(m, b+230, b+100, dw)
	goto bl
bc:
	dy = R<<5 | 8
	goto bd
a9:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+106))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = iD
	if 0 <= base.I32_extend16_s(p) {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+102))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gH
	goto a
ba:
	base.MemoryCopy(m, b+294, b+100, dC)
	goto bb
a2:
	dE = S<<5 | 8
	goto a3
aZ:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+106))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = iE
	if 0 <= base.I32_extend16_s(q) {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+102))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gO
	goto a
a0:
	base.MemoryCopy(m, b+358, b+100, dI)
	goto a1
aS:
	dK = T<<5 | 8
	goto aT
aP:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+106))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = iF
	if 0 <= base.I32_extend16_s(r) {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+102))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gV
	goto a
aQ:
	base.MemoryCopy(m, b+422, b+100, dO)
	goto aR
M:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g3 == x {
		goto bx
	}
by:
	m.StepsLeft = c - 1
	d = Fn1061(m, 28)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto bz
	}
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dW + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g7+dW<<2))) = d
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aT = au
	goto i
ap:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+356)))
	if g1&1 == 0 {
		goto M
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	if g2&1 == 0 {
		goto M
	}
	goto aq
bz:
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = cM
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = cM
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = cM
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dX + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g8+dX<<2))) = d
	m.StepsLeft = c - 1
	U = Fn1018(m, l)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		goto bA
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dZ = 0
	if base.B2i32(bN == dZ)|base.B2i32(bN == 25542640) == dZ {
		goto bB
	}
bC:
	d0 = U + 1
	if d0 == 0 {
		goto bD
	}
	m.StepsLeft = c - 1
	bO = Fn1061(m, d0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bO
	if bO != 0 {
		bP = bO
		goto O
	}
bE:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if g9 == 0 {
		goto P
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
P:
	V = b + 416
	W = d + 8
	hc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hc {
		goto b
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if uint32(d2) <= 31 {
		goto bG
	}
	hd = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d4 = base.I32_extend16_s(d2)
	if d4 < 0 {
		goto bH
	}
	s = d4 >> 5
bI:
	bR = s + 1
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	d5 = 0
	if base.B2i32(bS == d5)|base.B2i32(bS == 25542640) == d5 {
		goto bJ
	}
bK:
	if bR == 0 {
		goto bL
	}
	m.StepsLeft = c - 1
	bT = Fn1061(m, bR)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W))) = bT
	if bT == 0 {
		goto bM
	}
	if s < -1 {
		goto b
	}
	bU = bT
bN:
	he = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bV = int32(*(*int16)(unsafe.Add(a, uint32(V)+4)))
	if bV < 0 {
		goto bO
	}
	av = bV >> 5
bP:
	d7 = av & (av >> 31)
	d8 = av - d7
	if s < d8 {
		goto bQ
	}
	aw = d8
bR:
	d9 = 0
	if d9 <= s {
		goto bS
	}
	ax = d9
bT:
	if bR < ax {
		goto b
	}
	if 0 < ax {
		goto bU
	}
bV:
	if s|ax < 0 {
		goto b
	}
	hh = 0
	*(*uint8)(unsafe.Add(a, uint32(bU+aw))) = uint8(hh)
b:
	hi = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hi {
		goto f
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+356)))
	if hj&1 != 0 {
		goto f
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(bZ)
	h = b + 44
	b0 = b + 352
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+4)))
	b1 = base.I32_extend16_s(ee)
	if ee&17 != 0 {
		z = bZ
		goto Q
	}
	if b1&2 != 0 {
		z = b + 358
		goto Q
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	z = hk
Q:
	hl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hl {
		goto y
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if b1 < 0 {
		goto bW
	}
	i = b1 >> 5
bX:
	az = z
	X = i
bY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if X < 0 {
		goto bZ
	}
	if X == 0 {
		goto R
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	aA = hn
	eg = X - 1
b0:
	if uint32(aA&65535) <= 127 {
		goto b1
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 26
b3:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(b4)
	ew = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b4 < ew {
		goto b4
	}
b5:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if hJ == 0 {
		goto S
	}
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	if eG == 25542640 {
		goto S
	}
	m.StepsLeft = c - 1
	Fn1062(m, eG)
	a = m.M
	c = m.StepsLeft
S:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(eH)
	ch = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah != ch {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if cg != 0 {
		goto b7
	}
b8:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hM
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eI
	if eH == eI {
		goto T
	}
	m.StepsLeft = c - 1
	Fn1062(m, ch)
	a = m.M
	c = m.StepsLeft
T:
	hN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hN {
		goto U
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hP
	iG = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iG
	C = d + 12
	eJ = b + 8
	Y = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if Y == 0 {
		goto b9
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C)))
	eL = 0
	if base.B2i32(cj == eL)|base.B2i32(cj == 25542640) == eL {
		goto ca
	}
cb:
	eM = Y + 1
	if eM == 0 {
		goto cc
	}
	m.StepsLeft = c - 1
	ck = Fn1061(m, eM)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	if ck == 0 {
		goto V
	}
	eO = ck
cd:
	if Y != 0 {
		goto ce
	}
cf:
	hR = *(*int32)(unsafe.Add(a, uint32(C)))
	hS = 0
	*(*uint8)(unsafe.Add(a, uint32(hR+Y))) = uint8(hS)
V:
	hT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eP = 0
	hU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if base.B2i32(hT == eP)^base.B2i32(hU != eP) != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
U:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if hV == 0 {
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if eQ == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, eQ)
	a = m.M
	c = m.StepsLeft
f:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+292)))
	if hW&1 == 0 {
		goto cg
	}
ch:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	if h3&1 == 0 {
		goto ci
	}
cj:
	ad = b + 160
	ae = d + 24
	ia = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ia {
		goto c
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	if uint32(ff) <= 31 {
		goto ck
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fh = base.I32_extend16_s(ff)
	if fh < 0 {
		goto cl
	}
	v = fh >> 5
cm:
	cE = v + 1
	cF = *(*int32)(unsafe.Add(a, uint32(ae)))
	fi = 0
	if base.B2i32(cF == fi)|base.B2i32(cF == 25542640) == fi {
		goto cn
	}
co:
	if cE == 0 {
		goto cp
	}
	m.StepsLeft = c - 1
	cG = Fn1061(m, cE)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae))) = cG
	if cG == 0 {
		goto cq
	}
	if v < -1 {
		goto c
	}
	cH = cG
cr:
	ic = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(ad)+4)))
	if cI < 0 {
		goto cs
	}
	aP = cI >> 5
ct:
	fk = aP & (aP >> 31)
	fl = aP - fk
	if v < fl {
		goto cu
	}
	aQ = fl
cv:
	fm = 0
	if fm <= v {
		goto cw
	}
	aR = fm
cx:
	if cE < aR {
		goto c
	}
	if 0 < aR {
		goto cy
	}
cz:
	if v|aR < 0 {
		goto c
	}
	ig = 0
	*(*uint8)(unsafe.Add(a, uint32(cH+aQ))) = uint8(ig)
c:
	aT = 1
	goto i
bx:
	if x == 8 {
		goto cA
	}
	y = x << 1
cB:
	if y <= 0 {
		goto N
	}
	dR = y << 2
	if dR == 0 {
		goto cC
	}
	m.StepsLeft = c - 1
	dS = Fn1061(m, dR)
	a = m.M
	c = m.StepsLeft
	if dS == 0 {
		goto N
	}
	bL = dS
cD:
	if x <= 0 {
		goto W
	}
	if uint32(x) < uint32(y) {
		goto cE
	}
	dT = y
cF:
	dU = dT << 2
	if dU == 0 {
		goto W
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, bL, g4, dU)
W:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if g5 == 0 {
		goto X
	}
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dV == 25542640 {
		goto X
	}
	m.StepsLeft = c - 1
	Fn1062(m, dV)
	a = m.M
	c = m.StepsLeft
X:
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bL
	goto by
cA:
	y = 32
	goto cB
cC:
	bL = 25542640
	goto cD
cE:
	dT = x
	goto cF
O:
	if U != 0 {
		goto cG
	}
cH:
	ha = 0
	*(*uint8)(unsafe.Add(a, uint32(U+bP))) = uint8(ha)
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if hb != 0 {
		goto P
	}
	goto bF
bA:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dY = 0
	if base.B2i32(bM == dY)|base.B2i32(bM == 25542640) == dY {
		goto cI
	}
cJ:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto bE
cI:
	m.StepsLeft = c - 1
	Fn1062(m, bM)
	a = m.M
	c = m.StepsLeft
	goto cJ
bB:
	m.StepsLeft = c - 1
	Fn1062(m, bN)
	a = m.M
	c = m.StepsLeft
	goto bC
bD:
	d1 = 25542640
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d1
	bP = d1
	goto O
cG:
	base.MemoryCopy(m, bP, l, U)
	goto cH
bG:
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	d3 = 0
	if base.B2i32(bQ == d3)|base.B2i32(bQ == 25542640) == d3 {
		goto cK
	}
cL:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	goto b
cK:
	m.StepsLeft = c - 1
	Fn1062(m, bQ)
	a = m.M
	c = m.StepsLeft
	goto cL
bH:
	s = hd
	goto bI
bJ:
	m.StepsLeft = c - 1
	Fn1062(m, bS)
	a = m.M
	c = m.StepsLeft
	goto bK
bL:
	d6 = 25542640
	*(*int32)(unsafe.Add(a, uint32(W))) = d6
	bU = d6
	goto bN
bM:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
bO:
	av = he
	goto bP
bQ:
	aw = s
	goto bR
bS:
	ax = aw
	goto bT
bU:
	hf = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if bV&2 != 0 {
		goto cM
	}
	ea = hf
cN:
	bW = d7<<1 + ea
	bX = bU
	eb = aw + 1
cO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if uint32(ay) <= 127 {
		goto cP
	}
cQ:
	ec = 0
cR:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(ec)
	bY = 1
	ed = eb - bY
	if bY < ed {
		bW = bW + 2
		bX = bX + bY
		eb = ed
		goto cO
	}
	goto bV
cM:
	ea = b + 422
	goto cN
cP:
	hg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>3)&8188)+uint32(_consts[77])))
	if int32(uint32(hg)>>(uint(ay)%32))&1 != 0 {
		ec = ay
		goto cR
	}
	goto cQ
y:
	goto b3
bW:
	i = hm
	goto bX
R:
	hp = *(*int32)(unsafe.Add(a, uint32(h)+52))
	eh = 0
	m.StepsLeft = c - 1
	hq = Fn8438(m, h, i+hp+1, eh, l4)
	a = m.M
	c = m.StepsLeft
	if hq == eh {
		goto y
	}
	ei = *(*int32)(unsafe.Add(a, uint32(h)+52))
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < i {
		goto cS
	}
	et = ej
	eu = ei
cT:
	ev = eu + i
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ev
	hw = 0
	*(*uint8)(unsafe.Add(a, uint32(ev+et))) = uint8(hw)
	goto y
bZ:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if ef != 0 {
		aA = ef
		eg = X
		goto b0
	}
	goto R
b1:
	ho = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>3)&8188)+uint32(_consts[77])))
	if int32(uint32(ho)>>(uint(aA)%32))&1 != 0 {
		az = az + 2
		X = eg
		goto bY
	}
	goto b2
cS:
	b2 = ei + ej
	if i&1 != 0 {
		goto cU
	}
	em = b2
	en = z
	eo = i
cV:
	if i != 1 {
		goto cW
	}
cX:
	hu = *(*int32)(unsafe.Add(a, uint32(h)))
	hv = *(*int32)(unsafe.Add(a, uint32(h)+52))
	et = hu
	eu = hv
	goto cT
cU:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if uint32(aB) <= 127 {
		goto cY
	}
cZ:
	ek = 0
c0:
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(ek)
	el = 1
	em = b2 + el
	en = z + 2
	eo = i - el
	goto cV
cY:
	hr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>3)&8188)+uint32(_consts[77])))
	if int32(uint32(hr)>>(uint(aB)%32))&1 != 0 {
		ek = aB
		goto c0
	}
	goto cZ
cW:
	aC = em
	aD = en
	ep = eo + 2
c1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if uint32(aE) <= 127 {
		goto c2
	}
c3:
	eq = 0
c4:
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(eq)
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aD+2))))
	if uint32(aF) <= 127 {
		goto c5
	}
c6:
	er = 0
c7:
	*(*uint8)(unsafe.Add(a, uint32(aC+1))) = uint8(er)
	b3 = 2
	es = ep - b3
	if b3 < es {
		aC = aC + b3
		aD = aD + 4
		ep = es
		goto c1
	}
	goto cX
c2:
	hs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>3)&8188)+uint32(_consts[77])))
	if int32(uint32(hs)>>(uint(aE)%32))&1 != 0 {
		eq = aE
		goto c4
	}
	goto c3
c5:
	ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>3)&8188)+uint32(_consts[77])))
	if int32(uint32(ht)>>(uint(aF)%32))&1 != 0 {
		er = aF
		goto c7
	}
	goto c6
b4:
	b5 = 0
	ex = ew
c8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(h)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(hx+b5))))
	if ey != 32 {
		goto c9
	}
	cf = ex
da:
	eF = b5 + 1
	if eF < cf {
		b5 = eF
		ex = cf
		goto c8
	}
	goto b5
c9:
	f = b + 100
	hy = *(*int32)(unsafe.Add(a, uint32(b)+152))
	j = hy + 2
	ez = 0
	hz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ez < hz {
		cd = ez
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j <= A {
		cd = 1
		goto z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aG = b6 + 1
	B = j + A
	if base.B2i32(B <= j)|base.B2i32(B <= 0) != 0 {
		goto Y
	}
	m.StepsLeft = c - 1
	b7 = Fn1061(m, B)
	a = m.M
	c = m.StepsLeft
	if b7 == 0 {
		goto Y
	}
	if b6 < 0 {
		goto Z
	}
	if aG < A {
		goto db
	}
	b8 = A
dc:
	if b8 < B {
		goto dd
	}
	b9 = B
de:
	if b9 == 0 {
		goto Z
	}
	hA = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, b7, hA, b9)
Z:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if hB == 0 {
		goto aa
	}
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if eA == 25542640 {
		goto aa
	}
	m.StepsLeft = c - 1
	Fn1062(m, eA)
	a = m.M
	c = m.StepsLeft
aa:
	eB = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(eB)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	ce = eB
ab:
	if ce != 0 {
		goto df
	}
dg:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cf = hI
	goto da
z:
	ce = cd
	goto ab
Y:
	if j <= 0 {
		goto ac
	}
	m.StepsLeft = c - 1
	ca = Fn1061(m, j)
	a = m.M
	c = m.StepsLeft
	if ca == 0 {
		goto ac
	}
	if b6 < 0 {
		goto ad
	}
	if aG < A {
		goto dh
	}
	cb = A
di:
	if cb < j {
		goto dj
	}
	cc = j
dk:
	if cc == 0 {
		goto ad
	}
	hC = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, ca, hC, cc)
ad:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if hD == 0 {
		goto ae
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if eC == 25542640 {
		goto ae
	}
	m.StepsLeft = c - 1
	Fn1062(m, eC)
	a = m.M
	c = m.StepsLeft
ae:
	eD = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(eD)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	ce = eD
	goto ab
db:
	b8 = aG
	goto dc
dd:
	b9 = b8
	goto de
ac:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	cd = 0
	goto z
dh:
	cb = aG
	goto di
dj:
	cc = cb
	goto dk
df:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eE + 1
	hE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*uint8)(unsafe.Add(a, uint32(eE+hE))) = uint8(ey)
	hF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(hF+hG))) = uint8(hH)
	goto dg
b6:
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	hK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(hK)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	hL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hL
	goto T
b7:
	base.MemoryCopy(m, a0, ah, cg)
	goto b8
b9:
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	eK = 0
	if base.B2i32(ci == eK)|base.B2i32(ci == 25542640) == eK {
		goto dl
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	goto V
dl:
	m.StepsLeft = c - 1
	Fn1062(m, ci)
	a = m.M
	c = m.StepsLeft
	goto dm
ca:
	m.StepsLeft = c - 1
	Fn1062(m, cj)
	a = m.M
	c = m.StepsLeft
	goto cb
cc:
	eN = 25542640
	*(*int32)(unsafe.Add(a, uint32(C))) = eN
	eO = eN
	goto cd
ce:
	hQ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	base.MemoryCopy(m, eO, hQ, Y)
	goto cf
cg:
	Z = b + 288
	aa = d + 16
	hX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hX {
		goto d
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	if uint32(eR) <= 31 {
		goto dn
	}
	hY = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eT = base.I32_extend16_s(eR)
	if eT < 0 {
		goto do
	}
	t = eT >> 5
dp:
	cm = t + 1
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	eU = 0
	if base.B2i32(cn == eU)|base.B2i32(cn == 25542640) == eU {
		goto dq
	}
dr:
	if cm == 0 {
		goto ds
	}
	m.StepsLeft = c - 1
	co = Fn1061(m, cm)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa))) = co
	if co == 0 {
		goto dt
	}
	if t < -1 {
		goto d
	}
	cp = co
du:
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(Z)+4)))
	if cq < 0 {
		goto dv
	}
	aH = cq >> 5
dw:
	eW = aH & (aH >> 31)
	eX = aH - eW
	if t < eX {
		goto dx
	}
	aI = eX
dy:
	eY = 0
	if eY <= t {
		goto dz
	}
	aJ = eY
dA:
	if cm < aJ {
		goto d
	}
	if 0 < aJ {
		goto dB
	}
dC:
	if t|aJ < 0 {
		goto d
	}
	h2 = 0
	*(*uint8)(unsafe.Add(a, uint32(cp+aI))) = uint8(h2)
d:
	goto ch
dn:
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	eS = 0
	if base.B2i32(cl == eS)|base.B2i32(cl == 25542640) == eS {
		goto dD
	}
dE:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto d
dD:
	m.StepsLeft = c - 1
	Fn1062(m, cl)
	a = m.M
	c = m.StepsLeft
	goto dE
do:
	t = hY
	goto dp
dq:
	m.StepsLeft = c - 1
	Fn1062(m, cn)
	a = m.M
	c = m.StepsLeft
	goto dr
ds:
	eV = 25542640
	*(*int32)(unsafe.Add(a, uint32(aa))) = eV
	cp = eV
	goto du
dt:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto d
dv:
	aH = hZ
	goto dw
dx:
	aI = t
	goto dy
dz:
	aJ = aI
	goto dA
dB:
	h0 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if cq&2 != 0 {
		goto dF
	}
	eZ = h0
dG:
	cr = eW<<1 + eZ
	cs = cp
	e0 = aI + 1
dH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	if uint32(aK) <= 127 {
		goto dI
	}
dJ:
	e1 = 0
dK:
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(e1)
	ct = 1
	e2 = e0 - ct
	if ct < e2 {
		cr = cr + 2
		cs = cs + ct
		e0 = e2
		goto dH
	}
	goto dC
dF:
	eZ = b + 294
	goto dG
dI:
	h1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>3)&8188)+uint32(_consts[77])))
	if int32(uint32(h1)>>(uint(aK)%32))&1 != 0 {
		e1 = aK
		goto dK
	}
	goto dJ
ci:
	ab = b + 224
	ac = d + 20
	h4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < h4 {
		goto e
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+4)))
	if uint32(e3) <= 31 {
		goto dL
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	e5 = base.I32_extend16_s(e3)
	if e5 < 0 {
		goto dM
	}
	u = e5 >> 5
dN:
	cv = u + 1
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	e6 = 0
	if base.B2i32(cw == e6)|base.B2i32(cw == 25542640) == e6 {
		goto dO
	}
dP:
	if cv == 0 {
		goto dQ
	}
	m.StepsLeft = c - 1
	cx = Fn1061(m, cv)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx == 0 {
		goto dR
	}
	if u < -1 {
		goto e
	}
	cy = cx
dS:
	h6 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cz = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if cz < 0 {
		goto dT
	}
	aL = cz >> 5
dU:
	e8 = aL & (aL >> 31)
	e9 = aL - e8
	if u < e9 {
		goto dV
	}
	aM = e9
dW:
	fa = 0
	if fa <= u {
		goto dX
	}
	aN = fa
dY:
	if cv < aN {
		goto e
	}
	if 0 < aN {
		goto dZ
	}
d0:
	if u|aN < 0 {
		goto e
	}
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(cy+aM))) = uint8(h9)
e:
	goto cj
dL:
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	e4 = 0
	if base.B2i32(cu == e4)|base.B2i32(cu == 25542640) == e4 {
		goto d1
	}
d2:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	goto e
d1:
	m.StepsLeft = c - 1
	Fn1062(m, cu)
	a = m.M
	c = m.StepsLeft
	goto d2
dM:
	u = h5
	goto dN
dO:
	m.StepsLeft = c - 1
	Fn1062(m, cw)
	a = m.M
	c = m.StepsLeft
	goto dP
dQ:
	e7 = 25542640
	*(*int32)(unsafe.Add(a, uint32(ac))) = e7
	cy = e7
	goto dS
dR:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto e
dT:
	aL = h6
	goto dU
dV:
	aM = u
	goto dW
dX:
	aN = aM
	goto dY
dZ:
	h7 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if cz&2 != 0 {
		goto d3
	}
	fb = h7
d4:
	cA = e8<<1 + fb
	cB = cy
	fc = aM + 1
d5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(cA))))
	if uint32(aO) <= 127 {
		goto d6
	}
d7:
	fd = 0
d8:
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(fd)
	cC = 1
	fe = fc - cC
	if cC < fe {
		cA = cA + 2
		cB = cB + cC
		fc = fe
		goto d5
	}
	goto d0
d3:
	fb = b + 230
	goto d4
d6:
	h8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>3)&8188)+uint32(_consts[77])))
	if int32(uint32(h8)>>(uint(aO)%32))&1 != 0 {
		fd = aO
		goto d8
	}
	goto d7
ck:
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	fg = 0
	if base.B2i32(cD == fg)|base.B2i32(cD == 25542640) == fg {
		goto d9
	}
ea:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	goto c
d9:
	m.StepsLeft = c - 1
	Fn1062(m, cD)
	a = m.M
	c = m.StepsLeft
	goto ea
cl:
	v = ib
	goto cm
cn:
	m.StepsLeft = c - 1
	Fn1062(m, cF)
	a = m.M
	c = m.StepsLeft
	goto co
cp:
	fj = 25542640
	*(*int32)(unsafe.Add(a, uint32(ae))) = fj
	cH = fj
	goto cr
cq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto c
cs:
	aP = ic
	goto ct
cu:
	aQ = v
	goto cv
cw:
	aR = aQ
	goto cx
cy:
	id = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if cI&2 != 0 {
		goto eb
	}
	fn = id
ec:
	cJ = fk<<1 + fn
	cK = cH
	fo = aQ + 1
ed:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(cJ))))
	if uint32(aS) <= 127 {
		goto ee
	}
af:
	fp = 0
ef:
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(fp)
	cL = 1
	fq = fo - cL
	if cL < fq {
		cJ = cJ + 2
		cK = cK + cL
		fo = fq
		goto ed
	}
	goto cz
eb:
	fn = b + 166
	goto ec
ee:
	ie = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>3)&8188)+uint32(_consts[77])))
	if int32(uint32(ie)>>(uint(aS)%32))&1 != 0 {
		fp = aS
		goto ef
	}
	goto af
	goto af
}
func Fn11047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a3, e, a4, R, a5, y, S, T, a6, i, v, U, p, w, a7, z int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, h, V, bi, bj, bk, A int32
	var W, X, bl, bm, bn, bo, bp, q, r, Y, bq, br, Z, s, bs, aa int32
	var bt, d, bu, B, j, bv, b, ab, ac, bw, bx, by, bz, ad, bA, ae int32
	var C, bB, af, x, ag, bC, bD, bE, ah, ai, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, aj, ak, D, al, bQ, bR, bS, am, an, bT, bU int32
	var bV, bW, bX, bY, E, ao, bZ, F, b0, ap, b1, b2, b3, aq, b4, b5 int32
	var b6, b7, b8, b9, ar, as, ca, at, au, av, cb, cc, cd, aw, ax, ce int32
	var cf, ay, cg, ch, ci, cj, ck, cl, az, aA, cm, cn, co, cp, f, cq int32
	var aB, cr, cs, ct, aC, cu, cv, cw, cx, G, aD, k, aE, l, cy, cz int32
	var t, g, aF, n, aG, cA, cB, aH, H, I, J, aI, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, K, L, aJ int32
	var cT, N, cU, aK, cV, cW, cX, aL, cY, aM, cZ, c0, c1, c2, o, aN int32
	var c3, c4, c5, c6, aO, c7, c8, c9, da, db, dc, dd, de, df, u, dg int32
	var dh, di, dj, dk, dl, dm, aP, aQ, aR, aS, dn, do int32
	var dp, aT, aU, dq, dr, aV, O, aW, ds, P, aX, aY, aZ, a0, a1, Q int64
	var a2, dt int64
	_ = cm
	a3 = m.G0
	e = a3 - 48
	m.G0 = e
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(a4-8)))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = R
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 36
	y = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = a5
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(R+24))))
	if dp == 1 {
		goto y
	}
	T = e + 44
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	aT = *(*int64)(unsafe.Add(a, uint32(a6+16)))
	if aT&-4294967296 == -523986010112 {
		goto z
	}
	q = base.I32_wrap_i64(aT)
d:
	r = q
g:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 24
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	if r == 0 {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if br != 0 {
		goto B
	}
	Z = 8637704
C:
	dq = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dq
	s = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bs
	aa = e + 16
	bt = m.G0
	d = bt - 48
	m.G0 = d
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bu
	if l2 == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	aV = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(s))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aV
	O = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 32
	B = d + 24
	j = d + 40
	if O&-17179869184 == -532575944704 {
		goto F
	}
	if O&-4294967296 != -498216206336 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = O
	bv = m.G0
	b = bv - 80
	m.G0 = b
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8585395
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+36))
	do = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	m.G0 = e + 48
	m.StepsLeft = c
	return aS
y:
	S = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 808, S, 1)
	a = m.M
	c = m.StepsLeft
	aS = S
	goto m
J:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = c - 1
	i = Fn1190(m, l0)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(T)))
	U = v + 16
	aU = *(*int64)(unsafe.Add(a, uint32(U)))
	if uint64(aU) < 18446743571198377984 {
		goto c
	}
	p = base.I32_wrap_i64(aU)
	w = p & -1048576
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a7 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(w)+32))
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if a8 == 0 {
		goto c
	}
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(a9)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if ba == 1 {
		goto L
	}
M:
	bf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[18])))
	m.StepsLeft = c - 1
	Fn3508(m, bf, p, bh)
	a = m.M
	c = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(i) | -498216206336
	h = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if h == 0 {
		q = i
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if V != v {
		goto N
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+192))
	switch bi {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
N:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if bl != 1 {
		q = i
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if bm != 0 {
		q = i
		goto d
	}
	if V != 0 {
		goto Q
	}
R:
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = v
	bo = *(*int32)(unsafe.Add(a, uint32(h)+172))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(bo) < uint32(bp) {
		q = i
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, h, 21)
	a = m.M
	c = m.StepsLeft
	r = i
	goto g
K:
	r = 0
	goto g
L:
	bb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+68))
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd+172)))
	if bc != be {
		goto c
	}
	goto M
n:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = 0
	W = 1
	if uint32(A) <= uint32(W) {
		goto S
	}
	X = A
T:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = X
	r = i
	goto g
O:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+196))
	A = bk
	goto n
P:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+196))
	A = bj + 1
	goto n
S:
	X = W
	goto T
Q:
	m.StepsLeft = c - 1
	bn = Fn1126(m, h+160, h+188)
	a = m.M
	c = m.StepsLeft
	if bn == 0 {
		goto J
	}
	goto R
o:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = aP
	goto m
A:
	aP = 0
	aQ = y
	aR = Y
	goto o
B:
	Z = bq
	goto C
e:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	m.G0 = d + 48
	if u != 0 {
		goto U
	}
V:
	dj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aP = u
	aQ = dl
	aR = dm
	goto o
D:
	dr = *(*int64)(unsafe.Add(a, uint32(aa)))
	if dr&-17179869184 == -532575944704 {
		u = 1
		goto e
	}
	goto E
W:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(aN) | -498216206336
	db = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	de = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	m.StepsLeft = c - 1
	df = Fn1173(m, l0, e+32, d+8)
	a = m.M
	c = m.StepsLeft
	u = df
	goto e
G:
	aO = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 86, aO, 1)
	a = m.M
	c = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	da = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	u = aO
	goto e
p:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	u = 0
	goto e
q:
	m.StepsLeft = c - 1
	aN = Fn1391(m, l0, B, j, l2)
	a = m.M
	c = m.StepsLeft
	if aN != 0 {
		goto W
	}
	goto p
F:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -523986010112
	goto q
a:
	m.G0 = b + 80
	if o == 0 {
		goto p
	}
	goto q
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	o = 0
	goto a
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(j)))
	if a2&-4294967296 != -498216206336 {
		goto i
	}
	K = 1
	L = base.I32_wrap_i64(a2)
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	cT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	N = *(*int32)(unsafe.Add(a, uint32(cT)))
	if base.B2i32(N == 25515568)|base.B2i32(N == 25515592) != 0 {
		o = K
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if cU&48 == 0 {
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if aL == 0 {
		goto i
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	if cY != 0 {
		o = K
		goto a
	}
i:
	aM = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 85, aM, 1)
	a = m.M
	c = m.StepsLeft
	o = aM
	goto a
f:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	goto h
s:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	goto r
t:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	goto s
j:
	aA = 0
	cm = 8637760
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[19])))
	cp = m.G0
	f = cp - 32
	m.G0 = f
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cq
	aB = *(*int32)(unsafe.Add(a, _consts[14]))
	if aB == aA {
		goto Y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cw = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = c - 1
	cx = Fn5881(m, l0, 25515592, cv, aB, cw, 0)
	a = m.M
	c = m.StepsLeft
	G = cx
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	if G != 0 {
		goto u
	}
	l = 0
v:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	m.G0 = f + 32
	if l == 0 {
		goto f
	}
	t = 4
	Q = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l+48))) = Q
	if uint64(Q) < 18446743571198377984 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Q)&-1048576)))
	if g == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if aF != l {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(t) < uint32(n) {
		goto aa
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aH = cB + n
	if uint32(aH) < uint32(t) {
		goto k
	}
	H = 5
	I = aH
ab:
	if uint32(t) < uint32(n) {
		goto ac
	}
	J = n
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = J
	if uint32(H) < uint32(I) {
		goto ae
	}
	aI = H
af:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = aI - J
ag:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(l) | -498216206336
	goto t
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 48
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[78])))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b8 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 12
	aX = *(*int64)(unsafe.Add(a, uint32(B)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = 52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + ar
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9
	as = base.I32_wrap_i64(aX)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX&4294967295 | -498216206336
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	at = b + 72
	au = b + 60
	av = b + 16
	cb = *(*int32)(unsafe.Add(a, uint32(as)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aw = *(*int32)(unsafe.Add(a, uint32(cd)+20))
	if aw == 0 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if ax == 0 {
		goto w
	}
	m.StepsLeft = c - 1
	ce = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, au, at, av, j)
	a = m.M
	c = m.StepsLeft
	ay = ce
ah:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	az = 0
	if ay == az {
		o = az
		goto a
	}
	goto r
I:
	ab = 48
	ac = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[78])))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+56))
	ad = 52
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + ad
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz | 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 + 12
	aW = *(*int64)(unsafe.Add(a, uint32(B)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	ae = base.I32_wrap_i64(aW)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	C = l0 + ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW&4294967295 | -498216206336
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	af = b + 72
	x = b + ab
	ag = b + 60
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ah = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if ah != 0 {
		goto ai
	}
aj:
	m.StepsLeft = c - 1
	bF = Fn6978(m, l0, x, af, ag, j)
	a = m.M
	c = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	if bF == 0 {
		goto h
	}
ak:
	ds = *(*int64)(unsafe.Add(a, uint32(j)))
	if ds&-17179869184 != -532575944704 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[78])))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bO | 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	aj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(aj) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	ak = b + 72
	D = b + 16
	al = b + 36
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	am = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if am != 0 {
		goto al
	}
am:
	m.StepsLeft = c - 1
	bT = Fn6978(m, l0, x, ak, al, D)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	if bT != 0 {
		goto x
	}
	goto f
an:
	m.StepsLeft = c - 1
	bI = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, x, af, ag, j)
	a = m.M
	c = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	if bI == 0 {
		goto h
	}
	goto ak
ai:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ai != 0 {
		goto an
	}
	goto aj
x:
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if P&-17179869184 == -532575944704 {
		goto t
	}
	if P&-4294967296 != -498216206336 {
		goto l
	}
	E = base.I32_wrap_i64(P)
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	F = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if base.B2i32(F == 25515568)|base.B2i32(F == 25515592) != 0 {
		goto j
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if b0&48 == 0 {
		goto ao
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aq == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	if b4 != 0 {
		goto j
	}
l:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 85, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto f
ap:
	m.StepsLeft = c - 1
	bW = m.T0[an].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, x, ak, al, D)
	a = m.M
	c = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bW == 0 {
		goto f
	}
	goto x
al:
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if an != 0 {
		goto ap
	}
	goto am
ao:
	ap = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+132))
	m.StepsLeft = c - 1
	b3 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, ap, E)
	a = m.M
	c = m.StepsLeft
	if b3 == 0 {
		goto l
	}
	goto j
w:
	m.StepsLeft = c - 1
	cf = Fn6978(m, l0, au, at, av, j)
	a = m.M
	c = m.StepsLeft
	ay = cf
	goto ah
u:
	aD = 0
	m.StepsLeft = c - 1
	k = Fn3237(m, l0, 1, 0, f+20)
	a = m.M
	c = m.StepsLeft
	if k == aD {
		l = aD
		goto v
	}
	aY = base.I64_extend_i32_u(int32(8))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = aY | -541165879296
	if base.B2i32(aY&96 == 0) == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(659))
	m.StepsLeft = c - 1
	Fn1206(m, k, 1, f+24)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(k+32))) = 0
ar:
	aE = *(*int32)(unsafe.Add(a, uint32(co+448)))
	if aE != 0 {
		goto as
	}
at:
	l = k
	goto v
Y:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(ct+908)))
	if aC == 0 {
		m.StepsLeft = c - 1
		cu = Fn6768(m, l0, 1)
		a = m.M
		c = m.StepsLeft
		G = cu
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aC
	goto u
aq:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(k+32))) = aZ
	a0 = int64(*(*uint32)(unsafe.Add(a, _consts[14])))
	if a0 == aZ {
		goto au
	}
	a1 = a0 | -498216206336
av:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a1
	m.StepsLeft = c - 1
	Fn1206(m, k, 1, f+24)
	a = m.M
	c = m.StepsLeft
	goto ar
au:
	a1 = -532575944704
	goto av
as:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aE) | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, k, 3, f+24)
	a = m.M
	c = m.StepsLeft
	goto at
aw:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ag
k:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if cC != 1 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if cD != 0 {
		goto b
	}
	if aF != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = l
	cF = *(*int32)(unsafe.Add(a, uint32(g)+172))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(cF) < uint32(cG) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, g, 21)
	a = m.M
	c = m.StepsLeft
	goto b
aa:
	aG = 5
	if uint32(aG) < uint32(n) {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)+196))
	H = aG
	I = cA + n
	goto ab
ac:
	J = t
	goto ad
ae:
	aI = I
	goto af
ax:
	m.StepsLeft = c - 1
	cE = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if cE == 0 {
		goto aw
	}
	goto ay
X:
	aK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(aK)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+132))
	m.StepsLeft = c - 1
	cX = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, aK, L)
	a = m.M
	c = m.StepsLeft
	if cX == 0 {
		goto i
	}
	o = K
	goto a
U:
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(di-16))) = dt
	goto V
}
