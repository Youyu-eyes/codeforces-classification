// https://www.luogu.com.cn/problem/P3178
// 洛谷蓝 - 提高+/省选-

// 树链剖分

package main

import (
	"math/bits"
)

type node struct { depth, size, hson, fa, top, dfn int }

func solve() {
	n, m := II(), II()
	vals := make([]int, n)
	for i := range n {
		vals[i] = II()
	}
	g := make([][]int, n)
	for range n-1 {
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
		nodes[u] = node{depth: dep, size: size, hson: hson, fa: fa}
		return size
	}
	build(0, -1, 0)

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
	markTop(0, 0)

	dfnVals := make([]int, n)
	for i, x := range vals {
		dfnVals[nodes[i].dfn] = x
	}
	lzSgt := newLazySegmentTree(dfnVals)

	doPath := func(u, v int, do func(l, r int)) {
		ou, ov := nodes[u], nodes[v]
		for ; ou.top != ov.top; ou, ov = nodes[u], nodes[v] {
			topu, topv := nodes[ou.top], nodes[ov.top]
			if topu.depth < topv.depth {
				ou, ov = ov, ou
				u, v = v, u
				topu, topv = topv, topu
			}
			do(topu.dfn, ou.dfn)
			u = topu.fa
		}
		if ou.depth > ov.depth {
			ou, ov = ov, ou
		}
		do(ou.dfn, ov.dfn)
	}
	
	queryPath := func(u, v int) (sum int) { doPath(u, v, func(l, r int) { sum += lzSgt.query(1, l, r) }); return }
	updateSubtree := func(u, f int) { o := nodes[u]; lzSgt.update(1, o.dfn, o.dfn + o.size - 1, f) }

	for range m {
		op := II()
		switch op {
		case 1:
			x, a := II()-1, II()
			lzSgt.update(1, nodes[x].dfn, nodes[x].dfn, a)
		case 2:
			x, a := II()-1, II()
			updateSubtree(x, a)
		default:
			x := II()-1
			Println(queryPath(0, x))
		}
	}
}

const todoInit = 0
type info = int

type lazySeg []struct {
	l, r int
	sum  info
	todo int
}

func (lazySeg) mergeInfo(a, b info) info {
	return a + b
}

func (lazySeg) mergeTodo(a, b int) int {
	return a + b
}

func (t lazySeg) apply(o int, f int) {
	cur := &t[o]
	cur.sum += f * (cur.r - cur.l + 1)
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

// 调用时 o=1  [l,r] 0<=l<=r<=n-1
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

// 调用时 o=1  [l,r] 0<=l<=r<=n-1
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