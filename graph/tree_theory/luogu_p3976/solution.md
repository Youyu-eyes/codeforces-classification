# 【小白思路】树链剖分+买卖股票的最佳时机
## 思路
前置题解：[leetcode 121.买卖股票的最佳时机](https://leetcode.cn/problems/best-time-to-buy-and-sell-stock/solutions/4064016/xiao-bai-si-lu-bu-chong-yi-ge-si-kao-ti-a04f9/)

简化题意：给你一棵树和一些询问，每次询问先回答从 $a$ 到 $b$ 点的交易一次的最大收益，然后将 $a$ 到 $b$ 的路径上所有点权加上 $v$.

路径更新操作可以用树链剖分+Lazy线段树的模板解决，问题在于如何回答。

如果对于每个路径，枚举右维护左，则一条路径需要 $\mathcal{O}(n)$ 时间，总体需要 $\mathcal{O}(nm)$ 时间，会超时。

而对于 $a\rightarrow b$ 的路径，树链剖分后最多有 $\log n$ 条链，如果我们可以对路径上的链做枚举右，维护左的操作，只需要 $\mathcal{O}(\log n)$ 的时间。
### 问题一
但是如果买卖操作都在一条链上呢？如何同时维护一条链上的情况？

如前置题解中一样，在维护区间最值的同时维护链上的交易一次的最大收益，枚举右维护左的同时和本次链上的最大收益取 $\max$ 即可。

但是 $a\rightarrow b$ 的路径可以看作 $a\rightarrow lca(a,b)\rightarrow b$，$lca(a,b)\rightarrow b$ 的 $\textit{dfn}$ 序是从小到大的，但是 $a\rightarrow lca(a,b)$ 的 $\textit{dfn}$ 序是从大到小的，因此在维护 $\textit{revLR}$ 表示 $\textit{dfn}$ 从小到大的同时，需要维护 $\textit{revRL}$ 表示 $\textit{dfn}$ 从大到小的结果。
### 问题二
如何在跳跃过程中维护答案？

对于 $a\rightarrow lca(a,b)$，节点上跳的过程相当于枚举右维护左，$res.min$ 维护 $a\rightarrow lca(a,b)$ 的最小值，假设当前链的信息为 $cur$，则 
$$res.revRL=\max(res.revRL,cur.max-res.min,cur.revRL)$$
而 $lca(a,b)\rightarrow b$，节点上跳实际上是从 $b\rightarrow lca(a,b)$，先被枚举的是右侧链，相当于枚举左维护右，那么我们定义 $res.max$ 维护 $b\rightarrow lca(a,b)$ 的最大值（可以理解为数组的后缀最大值），则 $$res.revLR=\max(res.revLR,res.max-cur.min,cur.revLR)$$
最后用分治思想合并
- 如果买卖都在 $a\rightarrow lca(a,b)$ 中，则答案为 $res.revRL$
- 如果买卖都在 $lca(a,b)\rightarrow b$ 中，则答案为 $res.revLR$
- 如果买卖在两侧，则答案为 $res.max-res.min$
### Code
```go [sol-Go]
func solve() {
	n := II()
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
	type node struct { depth, size, hson, fa, top, dfn int }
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

	dfnVals := make([]info, n)
	for i, x := range vals {
		dfnVals[nodes[i].dfn] = info{x, x, 0, 0}
	}
	lzSgt := newLazySegmentTree(dfnVals)

	updatePath := func(u, v, add int) {
		ou, ov := nodes[u], nodes[v]
		for ; ou.top != ov.top; ou, ov = nodes[u], nodes[v] {
			topu, topv := nodes[ou.top], nodes[ov.top]
			if topu.depth < topv.depth {
				ou, ov = ov, ou
				u, v = v, u
				topu, topv = topv, topu
			}
			lzSgt.update(1, topu.dfn, ou.dfn, add)
			u = topu.fa
		}
		if ou.depth > ov.depth {
			ou, ov = ov, ou
		}
		lzSgt.update(1, ou.dfn, ov.dfn, add)
	}

	queryPath := func(u, v int) int {
		res := info{inf, 0, 0, 0}
		queryRL := func(l, r int) {
			cur := lzSgt.query(1, l, r)
			res.revRL = max(res.revRL, cur.max - res.min, cur.revRL)
			res.min = min(res.min, cur.min)
		}
		queryLR := func(l, r int) {
			cur := lzSgt.query(1, l, r)
			res.revLR = max(res.revLR, res.max - cur.min, cur.revLR)
			res.max = max(res.max, cur.max)
		}

		ou, ov := nodes[u], nodes[v]
		for ; ou.top != ov.top; ou, ov = nodes[u], nodes[v] {
			topu, topv := nodes[ou.top], nodes[ov.top]
			if topu.depth > topv.depth {
				queryRL(topu.dfn, ou.dfn)
				u = topu.fa
			} else {
				queryLR(topv.dfn, ov.dfn)
				v = topv.fa
			}
		}
		if ou.depth > ov.depth {
			queryRL(ov.dfn, ou.dfn)
		} else {
			queryLR(ou.dfn, ov.dfn)
		}
		return max(res.revRL, res.revLR, res.max - res.min)
	}

	m := II()
	for range m {
		a, b, v := II()-1, II()-1, II()
		Println(queryPath(a, b))
		updatePath(a, b, v)
	}
}

const todoInit = 0
type info struct {
	min, max, revLR, revRL int
}

type lazySeg []struct {
	l, r int
	info
	todo int
}

func (lazySeg) mergeInfo(a, b info) (res info) {
	res.min = min(a.min, b.min)
	res.max = max(a.max, b.max)
	res.revLR = max(max(a.revLR, b.revLR), b.max - a.min)
	res.revRL = max(max(a.revRL, b.revRL), a.max - b.min)
	return
}

func (lazySeg) mergeTodo(a, b int) int {
	return a + b
}

func (t lazySeg) apply(o int, f int) {
	cur := &t[o]
	cur.max += f
	cur.min += f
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
```

### 复杂度

- 时间复杂度: $\mathcal{O}(n+m\log^2 n)$
- 空间复杂度: $\mathcal{O}(n)$

更多模板请见 [我的github仓库](https://github.com/Youyu-eyes/algorithm_go)，感谢关注