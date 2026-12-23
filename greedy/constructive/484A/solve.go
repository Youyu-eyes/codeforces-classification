// https://codeforces.com/problemset/problem/484/A
// 1700
// 构造，从低位向高位贪心

// 首先最小一定不能小于 l
// 从低到高依次将位置位 1，如果新数不超过 r 则将第 i 位置位 1

// 贪心正确性证明：
// 如果存在一个置位更多的数，则多出来的置位在最小的 0 上，但是最小的 0 我们枚举过了，不存在
// 如果存在一个更小的数，则必须删除一个 1，由于后缀都是 1，因此删除一个 1 会导致置位变小，不合法

// 时间复杂度：O(logU)，其中 U 是值域
// 空间复杂度：O(1)

package main

import (
	"math/bits"
)

func solve() {
	l, r := II(), II()
	ans := l
	for i := 0; i < bits.Len(uint(r)); i++ {
		if ans | 1<<i > r {
			Println(ans)
			return
		}
		ans |= 1<<i
	}
	Println(ans)
}