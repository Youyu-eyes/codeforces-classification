// https://www.luogu.com.cn/problem/P4092
// 洛谷蓝 - 提高+/省选-

// 树链剖分 + 线段树

// 线段树维护区间中深度最小的节点
// 合并区间比较节点深度
// 将 nodes 放在外面定义，就可以做到只维护节点编号

// 时间复杂度：O(nlog^2 n)
// 空间复杂度：O(n)

package main

import (
	"math/bits"
)

type node struct {
	depth, size, hson, fa, top, dfn int
}

var nodes []node

func solve() {
	n, m := II(), II()
	g := make([][]int, n)
	for range n-1 {
		u, v := II()-1, II()-1
		g[u] = append(g[u], v)
		g[v] = append(g[v], u)
	}
	nodes = make([]node, n)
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
	for i := range n {
		dfnVals[nodes[i].dfn] = 0
	}
	sgt := newSegmentTree(dfnVals)
	doPath := func(u, v int, do func(l, r int)) {
		ou, ov := nodes[u], nodes[v]
		for ; ou.top != ov.top; ou, ov = nodes[u], nodes[v] {
			topu, topv := nodes[ou.top], nodes[ov.top]
			if topu.depth < topv.depth {
				topu, topv = topv, topu
				u, v = v, u
				ou, ov = ov, ou
			}
			do(topu.dfn, ou.dfn)
			u = topu.fa
		}
		if ou.depth > ov.depth {
			ou, ov = ov, ou
		}
		do(ou.dfn, ov.dfn)
	}
	queryPath := func(x int) (res int) {
		do := func(l, r int) {
			cur := sgt.query(1, l, r)
			if nodes[res].depth < nodes[cur].depth {
				res = cur
			}
		}
		doPath(x, 0, do)
		return
	}
	for range m {
		op, x := IB(), II()-1
		if op == 'C' {
			sgt.update(1, nodes[x].dfn, x)
		} else {
			Println(queryPath(x)+1)
		}
	}
}

type info = int

type seg []struct {
	l, r int
	val  info
}

func (seg) mergeInfo(a, b info) info {
	if nodes[a].depth > nodes[b].depth {
		return a
	}
	return b
}

func (t seg) maintain(o int) {
	t[o].val = t.mergeInfo(t[o<<1].val, t[o<<1|1].val)
}

func (t seg) build(a []info, o, l, r int) {
	t[o].l, t[o].r = l, r
	if l == r {
		t[o].val = a[l]
		return
	}
	m := (l + r) >> 1
	t.build(a, o<<1, l, m)
	t.build(a, o<<1|1, m+1, r)
	t.maintain(o)
}

// 调用时 o=1  0<=i<=n-1
func (t seg) update(o, i int, val info) {
	if t[o].l == t[o].r {
		t[o].val = val
		return
	}
	m := (t[o].l + t[o].r) >> 1
	if i <= m {
		t.update(o<<1, i, val)
	} else {
		t.update(o<<1|1, i, val)
	}
	t.maintain(o)
}

// 调用时 o=1  [l,r] 0<=l<=r<=n-1
func (t seg) query(o, l, r int) info {
	if l <= t[o].l && t[o].r <= r {
		return t[o].val
	}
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

func newSegmentTree(a []info) seg {
	n := len(a)
	if n == 0 {
		panic("slice can't be empty")
	}
	t := make(seg, 2<<bits.Len(uint(n-1)))
	t.build(a, 1, 0, n-1)
	return t
}