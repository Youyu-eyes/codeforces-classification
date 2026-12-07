// https://codeforces.com/problemset/problem/1353/D
// 1600
// 构造

// 思考一种暴力的做法
// 遍历 n 次填数，每一次填数前，用分组循环暴力地统计最长空子数组的长度和位置
// 最暴力的思想是 O(n^2) 的

// 思考填完数之后会对数组造成的影响
// 0 0 0 1 0 0 0
// 会被分成左右两个空数组
// 每次循环我们需要找到最长的空子数组，这启发我们用一个最大堆存储当前数组中空子数组的长度和位置
// 每次填数后，新增两个空子数组（如果当前子数组长度为 1，则不产生新的），计算长度和左端点，入堆
// 每次查找，只需找堆中长度最长，左端点最小的子数组即可

// 剩下的难点就是如何不用 if-else，用数学的方法计算下标，将代码写的优雅
// 建议开码之前在草稿纸上将下标计算清楚

// 时间复杂度：O(nlogn)
// 空间复杂度：O(n)

package main

import (
	"container/heap"
)

func solve() {
	n := II()
	nums := make([]int, n)
	h := &hp{pair{n, 0}}
	for i := range n {
		p := heap.Pop(h).(pair)
		half := (p.len-1) / 2
		nums[p.left + half] = i+1
		if p.len > 1 {
			heap.Push(h, pair{half, p.left})
			heap.Push(h, pair{ p.len/2, p.left+half+1})
		}
	}
	for _, x := range nums {
		Print(x, " ")
	}
	Println()
}

type pair struct{ len, left int }
type hp []pair

func (h hp) Len() int           { return len(h) }
func (h hp) Less(i, j int) bool { return h[i].len > h[j].len || h[i].len == h[j].len && h[i].left < h[j].left }
func (h hp) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *hp) Push(v any)        { *h = append(*h, v.(pair)) }
func (h *hp) Pop() (v any)      { a := *h; *h, v = a[:len(a)-1], a[len(a)-1]; return }