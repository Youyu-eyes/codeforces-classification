// https://www.luogu.com.cn/problem/P4097
// 洛谷蓝 - 提高+/省选-

// 李超线段树模板题

package main

import (
	"math"
	"math/bits"
)

func solve() {
	n := II()
	lastAns := 0
	id := 1
	lcSgt := newLcSeg(39990)

	calx := func(x int) int {
		return (x + lastAns - 1) % 39989 + 1
	}
	caly := func(y int) int {
		return (y + lastAns - 1) % MOD + 1
	}

    type PointLine struct {
        y, id int
    }
    point := make([]PointLine, 39990)

	for range n {
        op := II()
        if op == 0 {
            x := calx(II())

            ln := lcSgt.query(1, x)
            ans := ln.id

            if point[x].id != 0 {
                vy := ln.calc(x)
                py := float64(point[x].y)

                if py > vy+eps ||
                    (math.Abs(py-vy) <= eps && point[x].id < ans) {
                    ans = point[x].id
                }
            }

            Println(ans)
            lastAns = ans
        } else {
            x0, y0 := calx(II()), caly(II())
            x1, y1 := calx(II()), caly(II())

            if x0 == x1 {
                yy := max(y0, y1)
                if yy > point[x0].y ||
                    (yy == point[x0].y && id < point[x0].id) {
                    point[x0] = PointLine{yy, id}
                }
            } else {
                k := float64(y1-y0)/float64(x1-x0)
				b := float64(y1)-float64(x1)*k
				lcSgt.insert(1, min(x0, x1), max(x0, x1), line{k, b, id})
            }

            id++
        }
    }
}

type line struct {
	k, b float64
	id   int
}

func newLine() line {
	return line{k: 0, b: -inf, id: 0}
}

func (l line) calc(x int) float64 {
	return l.k*float64(x) + l.b
}

// 李超线段树 (浮点数版)
type lcSeg []struct {
	l, r int
	line line
}

func (lcSeg) better(a, b line, x int) line {
	if a.id == 0 {
		return b
	}
	if b.id == 0 {
		return a
	}
	va, vb := a.calc(x), b.calc(x)
	if va-vb > eps {
		return a
	}
	if vb-va > eps {
		return b
	}
	if a.id < b.id {
		return a
	}
	return b
}

func (t lcSeg) build(o, l, r int) {
	t[o].l, t[o].r = l, r
	t[o].line = newLine()
	if l == r {
		return
	}
	m := (l + r) >> 1
	t.build(o<<1, l, m)
	t.build(o<<1|1, m+1, r)
}

func (t lcSeg) update(o int, nl line) {
	l, r := t[o].l, t[o].r
	m := (l + r) >> 1
	old := t[o].line

	if nl.calc(m) > old.calc(m) + eps {
		t[o].line, nl = nl, old
	}
	if l == r {
		return
	}
	if nl.calc(l) > t[o].line.calc(l)+eps {
		t.update(o<<1, nl)
	} else if nl.calc(r) > t[o].line.calc(r)+eps {
		t.update(o<<1|1, nl)
	}
}

func (t lcSeg) insert(o, l, r int, nl line) {
	if t[o].l > r || t[o].r < l {
		return
	}
	if l <= t[o].l && t[o].r <= r {
		t.update(o, nl)
		return
	}
	t.insert(o<<1, l, r, nl)
	t.insert(o<<1|1, l, r, nl)
}

func (t lcSeg) queryNode(o, x int) line {
	if t[o].l == t[o].r {
		return t[o].line
	}
	m := (t[o].l + t[o].r) >> 1
	var child line
	if x <= m {
		child = t.queryNode(o<<1, x)
	} else {
		child = t.queryNode(o<<1|1, x)
	}
	return t.better(t[o].line, child, x)
}

// 查询 x 坐标上的 Line
func (t lcSeg) query(o, x int) line {
	return t.queryNode(o, x)
}

// 建立范围 [0, n] 的李超线段树
func newLcSeg(n int) lcSeg {
	t := make(lcSeg, 2<<bits.Len(uint(n)))
	t.build(1, 0, n)
	return t
}
