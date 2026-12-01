// https://www.luogu.com.cn/problem/P3384
// 洛谷蓝 - 提高+/省选-

// 【模板】重链剖分

package main

import (
	"math/bits"
)

type node struct {
	depth, size, hson, fa, top, dfn int
}

func solve() {
	n, m, root := II(), II(), II()-1
	MOD = II()

	val := make([]int, n)
	for i := range val {
		val[i] = II() % MOD
	}

	g := make([][]int, n)
	for range n - 1 {
		u, v := II()-1, II()-1
		g[u] = append(g[u], v)
		g[v] = append(g[v], u)
	}

	nodes := make([]node, n)

	var build func(int, int, int) int
	build = func(u, fa, dep int) int {
		size, hsz, hson := 1, 0, -1

		for _, v := range g[u] {
			if v != fa {
				sz := build(v, u, dep+1)
				size += sz

				if sz > hsz {
					hsz = sz
					hson = v
				}
			}
		}

		nodes[u] = node{
			depth: dep,
			size:  size,
			hson:  hson,
			fa:    fa,
		}
		return size
	}
	build(root, -1, 0)

	dfn := 0
	var markTop func(int, int)
	markTop = func(u, top int) {
		o := &nodes[u]
		o.top = top
		o.dfn = dfn
		dfn++

		if o.hson != -1 {
			markTop(o.hson, top)

			for _, v := range g[u] {
				if v != o.fa && v != o.hson {
					markTop(v, v)
				}
			}
		}
	}
	markTop(root, root)

	dfnVal := make([]int, n)
	for i, x := range val {
		dfnVal[nodes[i].dfn] = x % MOD
	}

	lzSgt := newLazySegmentTree(dfnVal)

	updatePath := func(u, v, f int) {
		f %= MOD

		for nodes[u].top != nodes[v].top {
			if nodes[nodes[u].top].depth < nodes[nodes[v].top].depth {
				u, v = v, u
			}

			top := nodes[u].top
			lzSgt.update(1, nodes[top].dfn, nodes[u].dfn, f)
			u = nodes[top].fa
		}

		if nodes[u].depth > nodes[v].depth {
			u, v = v, u
		}

		lzSgt.update(1, nodes[u].dfn, nodes[v].dfn, f)
	}

	queryPath := func(u, v int) (sum int) {
		for nodes[u].top != nodes[v].top {
			if nodes[nodes[u].top].depth < nodes[nodes[v].top].depth {
				u, v = v, u
			}

			top := nodes[u].top
			sum += lzSgt.query(1, nodes[top].dfn, nodes[u].dfn)

			if sum >= MOD {
				sum -= MOD
			}

			u = nodes[top].fa
		}

		if nodes[u].depth > nodes[v].depth {
			u, v = v, u
		}

		sum += lzSgt.query(1, nodes[u].dfn, nodes[v].dfn)
		if sum >= MOD {
			sum -= MOD
		}

		return
	}

	updateSubtree := func(u, f int) {
		f %= MOD
		o := nodes[u]
		lzSgt.update(1, o.dfn, o.dfn+o.size-1, f)
	}

	querySubtree := func(u int) int {
		o := nodes[u]
		return lzSgt.query(1, o.dfn, o.dfn+o.size-1)
	}

	for range m {
		op := II()

		switch op {
		case 1:
			x, y, z := II()-1, II()-1, II()
			updatePath(x, y, z)

		case 2:
			x, y := II()-1, II()-1
			Println(queryPath(x, y))

		case 3:
			x, z := II()-1, II()
			updateSubtree(x, z)

		default:
			x := II()-1
			Println(querySubtree(x))
		}
	}
}

// ----------------- 线段树开始 ----------------- //

const todoInit = 0

type info = int

type lazySeg []struct {
	l, r int
	sum  info
	todo int
}

func (lazySeg) mergeInfo(a, b info) info {
	s := a + b
	if s >= MOD {
		s -= MOD
	}
	return s
}

func (lazySeg) mergeTodo(a, b int) int {
	s := a + b
	if s >= MOD {
		s -= MOD
	}
	return s
}

func (t lazySeg) apply(o int, f int) {
	cur := &t[o]

	cur.sum = (cur.sum + f*(cur.r-cur.l+1)) % MOD
	cur.todo = t.mergeTodo(f, cur.todo)
}

func (t lazySeg) maintain(o int) {
	t[o].sum = t.mergeInfo(t[o<<1].sum, t[o<<1|1].sum)
}

func (t lazySeg) spread(o int) {
	f := t[o].todo
	if f == todoInit {
		return
	}

	t.apply(o<<1, f)
	t.apply(o<<1|1, f)
	t[o].todo = todoInit
}

func (t lazySeg) build(a []info, o, l, r int) {
	t[o].l, t[o].r = l, r
	t[o].todo = todoInit

	if l == r {
		t[o].sum = a[l]
		return
	}

	m := (l + r) >> 1
	t.build(a, o<<1, l, m)
	t.build(a, o<<1|1, m+1, r)
	t.maintain(o)
}

// 调用时 o=1，区间为 [l,r]
func (t lazySeg) update(o, l, r int, f int) {
	if l <= t[o].l && t[o].r <= r {
		t.apply(o, f)
		return
	}

	t.spread(o)

	m := (t[o].l + t[o].r) >> 1

	if l <= m {
		t.update(o<<1, l, r, f)
	}
	if m < r {
		t.update(o<<1|1, l, r, f)
	}

	t.maintain(o)
}

// 调用时 o=1，区间为 [l,r]
func (t lazySeg) query(o, l, r int) info {
	if l <= t[o].l && t[o].r <= r {
		return t[o].sum
	}

	t.spread(o)

	m := (t[o].l + t[o].r) >> 1

	if r <= m {
		return t.query(o<<1, l, r)
	}
	if m < l {
		return t.query(o<<1|1, l, r)
	}

	lRes := t.query(o<<1, l, r)
	rRes := t.query(o<<1|1, l, r)

	return t.mergeInfo(lRes, rRes)
}

func newLazySegmentTree(a []info) lazySeg {
	n := len(a)
	if n == 0 {
		panic("slice can't be empty")
	}

	t := make(lazySeg, 2<<bits.Len(uint(n-1)))
	t.build(a, 1, 0, n-1)
	return t
}
