// https://codeforces.com/contest/1328/problem/D
// 1800
// 构造

// 实际上并不需要每个连续段填同样的数字
// 如果相邻两个数填不同的数字，就可以做到满足条件
// 1 2 1 2 1 2 1 ...
// 手玩一下会发现，3 种颜色一定可以满足

// 如果所有数字都相同
// - 则只需要一个颜色

// 如果偶数个数
// - 则可以 1 2 1 2 ...

// 如果奇数个数，但有相邻相同的数
// 从相邻数中间断开，1 2 1 2 ... 染色
// 此时末尾一定是 1，但是数字首位相同，因此允许同色

// 如果奇数个数，且无相邻相同数
// 1 2 1 2 ... 染色
// 最后一个数改成 3 即可

// 第 2，3 种情况可以合并，只需要 2 种颜色

// 时间复杂度：O(n)
// 空间复杂度：O(n)，如果每次分类讨论直接输出（或在 a 数组上原地修改），可以做到额外 O(1) 空间，不包含 a 数组

package main

func solve() {
	n := II()
	a := make([]int, n)
	a[0] = II()
	allsame := true
	adjsame := -1
	for i := 1; i < n; i++ {
		a[i] = II()
		if a[i] != a[0] {
			allsame = false
		}
		if a[i] == a[i-1] {
			adjsame = i
		}
	}
	if a[n-1] == a[0] {
        adjsame = 0
    }
	ans := make([]int, n)
	color := 1
	if allsame {
		Println(1)
		for i := range n {
			ans[i] = 1
		}
	} else if n&1 == 0 || adjsame >= 0 {
		Println(2)
		for i := range n {
			ans[(adjsame+i+n)%n] = color
			color = 3 - color
		}
	} else {
		Println(3)
		for i := range n {
			ans[i] = color
			color = 3 - color
		}
		ans[n-1] = 3
	}
	for _, x := range ans {
		Print(x, " ")
	}
	Println()
}