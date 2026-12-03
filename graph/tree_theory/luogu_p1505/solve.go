// https://www.luogu.com.cn/problem/P1505
// 洛谷蓝 - 提高+/省选-

// 重链剖分 + lazy线段树

package main

import (
	"math/bits"
)

type edge struct {
	to, wt int
}

type node struct {
	depth, size, hson, fa, top, dfn int
}

func solve() {
	n := II()
	g := make([][]edge, n)
	edges := make([][3]int, n-1)
	for i := range n-1 {
		u, v, wt := II(), II(), II()
		g[u] = append(g[u], edge{v, wt})
		g[v] = append(g[v], edge{u, wt})
		edges[i] = [3]int{u, v, wt}
	}
	nodes := make([]node, n)
	var build func(int, int, int) int
	build = func(u, fa, dep int) int {
		size, hsz, hson := 1, 0, -1
		for _, e := range g[u] {
			v := e.to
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
			for _, e := range g[u] {
				v := e.to
				if v != o.fa && v != o.hson {
					markTop(v, v)
				}
			}
		}
	}
	markTop(0, 0)

    deper := func(u, v int) int {
        d := u
        if nodes[u].depth < nodes[v].depth {
            d = v
        }
        return d
    }
    dfsVals := make([]info, n)
    for _, e := range edges {
        u, v, wt := e[0], e[1], e[2]
        d := deper(u, v)
        dfsVals[nodes[d].dfn] = info{wt, wt, wt}
    }
    lzSgt := newLazySegmentTree(dfsVals)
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
        if ou.dfn+1 <= ov.dfn {
    		do(ou.dfn+1, ov.dfn)
		}
    }
	updatePath := func(u, v int) { doPath(u, v, func(l, r int) { lzSgt.update(1, l, r, 1) }) }
    queryPath := func(u, v int) info {
		if u == v {
			return [3]int{0, 0, 0}
		}
		res := info{0, inf, -inf}
		do := func(l, r int) {
			cur := lzSgt.query(1, l, r)
			res[0] += cur[0]
			res[1] = min(res[1], cur[1])
			res[2] = max(res[2], cur[2])
		}
        doPath(u, v, do)
        return res
    }
	m := II()
	for range m {
		op := IS()
		switch op {
			case "C":
				i, x := II()-1, II()
				d := deper(edges[i][0], edges[i][1])
				lzSgt.updateOne(1, nodes[d].dfn, info{x, x, x})
			case "N":
				u, v := II(), II()
				updatePath(u, v)
			case "SUM":
				u, v := II(), II()
				res := queryPath(u, v)
				Println(res[0])
			case "MIN":
				u, v := II(), II()
				res := queryPath(u, v)
				Println(res[1])
			default:
				u, v := II(), II()
				res := queryPath(u, v)
				Println(res[2])
		}
	}
}

const todoInit = 0
type info = [3]int

type lazySeg []struct {
	l, r int
	info
	todo int
}

func (lazySeg) mergeInfo(a, b info) (res info) {
	res[0] = a[0] + b[0]
	res[1] = min(a[1], b[1])
	res[2] = max(a[2], b[2])
	return
}

func (lazySeg) mergeTodo(a, b int) int {
	return a ^ b
}

func (t lazySeg) apply(o int, f int) {
	cur := &t[o]
	cur.info[0] = -cur.info[0]
	cur.info[1], cur.info[2] = -cur.info[2], -cur.info[1]
	cur.todo = t.mergeTodo(f, cur.todo)
}

func (t lazySeg) maintain(o int) {
	t[o].info = t.mergeInfo(t[o<<1].info, t[o<<1|1].info)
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
		t[o].info = a[l]
		return
	}
	m := (l + r) >> 1
	t.build(a, o<<1, l, m)
	t.build(a, o<<1|1, m+1, r)
	t.maintain(o)
}

func (t lazySeg) updateOne(o, i int, val info) {
	if t[o].l == t[o].r {
		t[o].info = val
		t[o].todo = todoInit
		return
	}
	t.spread(o)
	m := (t[o].l + t[o].r) >> 1
	if i <= m {
		t.updateOne(o<<1, i, val)
	} else {
		t.updateOne(o<<1|1, i, val)
	}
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
		return t[o].info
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