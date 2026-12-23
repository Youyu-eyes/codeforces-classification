// https://codeforces.com/problemset/problem/220/B
// 1800
// 离线查询 + 莫队

// 莫队板子题
// 如果加入 x 之前，cnt[x] = x-1，则加入后 cnt[x] = x，那么 res++
// 如果加入 x 之前，cnt[x] = x，则加入后 cnt[x] = x-1，那么 res--
// 删除同理
// 用数组维护 cnt，需要将 nums 离散化

// 同根号复杂度做法可能还有分块

// 官解给了一种 nlogn 时间的做法，也有树状数组做法
// 所以本题做法非常多，仁者见仁智者见智，但是莫队肯定是最板子，最不需要动脑子的做法

// 时间复杂度：O(n\sqrt{n})
// 空间复杂度：O(n)

package main

import (
	"math"
	"slices"
	"sort"
)

func solve() {
	n, m := II(), II()
	nums := make([]int, n)
	for i := range n {
		nums[i] = II()
	}
	sorted := slices.Clone(nums)
	slices.Sort(sorted)
	sorted = slices.Compact(sorted)

	a := make([]int, n)
	for i, x := range nums {
		a[i] = sort.SearchInts(sorted, x)
	}

	queries := make([][2]int, m)
	for i := range m {
		queries[i][0] = II()-1
		queries[i][1] = II()-1
	}

	B := int(math.Ceil(float64(n) / math.Sqrt(float64(m))))

	// 双开区间莫队
	type query struct {
		id int
		l, r int // (l, r)
		qIdx int
	}
	qs := make([]query, m)

	
	ans := make([]int, m)
	for qi := range m {
		l, r := queries[qi][0], queries[qi][1]
		qs[qi] = query{l / B, l - 1, r + 1, qi}
	}

	// 奇偶排序优化
	slices.SortFunc(qs, func(a, b query) int {
		if a.id != b.id {
			return a.id - b.id
		}
		// 奇数块 r 降序，偶数块 r 升序
		if a.id & 1 == 1 {
			return b.r - a.r
		}
		return a.r - b.r
	})

	res := 0
	cnt := make([]int, n)
	add := func(i, x int) {
		if cnt[x] == nums[i]-1 {
			res++
		}
		if cnt[x] == nums[i] {
			res--
		}
		cnt[x]++
	}

	del := func(i, x int) {
		if cnt[x] == nums[i]+1 {
			res++
		}
		if cnt[x] == nums[i] {
			res--
		}
		cnt[x]--
	}

	// 初始化左右端点
	l, r := -1, 0

	for _, b := range qs {		
		// 右端点右移
		for ; r < b.r; r++ {
			add(r, a[r])
		}

		// 左端点左移
		for ; l > b.l; l-- {
			add(l, a[l])
		}

		// 右端点左移
		// 开区间，先左移再删除
		for r > b.r {
			r--
			del(r, a[r])
		}

		// 左端点右移
		// 开区间，先右移再删除
		for l < b.l {
			l++
			del(l, a[l])
		}

		ans[b.qIdx] = res
	}
	for _, x := range ans {
		Println(x)
	}
}