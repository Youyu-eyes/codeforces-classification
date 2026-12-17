// https://codeforces.com/problemset/problem/1364/C
// 1600
// MEX

// MEX{b[0], b[1], b[2], ..., b[i-1]} = a[i-1]
// MEX{b[0], b[1], b[2], ..., b[i-1], b[i]} = a[i]
// 若 a[i-1] < a[i]
// 如果 b[i] != a[i-1]，那么由于 a[i-1] < a[i]，且上式中没有出现
// 下式由于 b[i] != a[i-1]，因此也没有出现 a[i-1]
// 则 MEX{b[0, i]} = a[i-1]
// 因此 b[i] = a[i-1]

// 若 a[i-1] = a[i]
// 则 b[i] 如果填 a 中出现的数，比如 a[j]
// 则到 MEX{b[0, j]} 时，由于 b[i] = a[j]，因此 MEX{b[0, j]} != a[j]
// 因此 b[i] 只能填 a 中没有出现过的数

// 由于 a 单调递增，可以证明 b[i] 在 a[i-1] = a[i] 时
// 按升序填 a 中没有出现过的数即可
// 可以证明这种填法是没有遗漏情况的，即对于任意满足条件的 a
// 我们总能找到合法的 b

// 代码实现时，b 中填的最大的数不会超过 2n

// 时间复杂度：O(n)
// 空间复杂度：O(n)

package main

func solve() {
	n := II()
	a := make([]int, n)
	has := make([]bool, 2*n+1)
	for i := range a {
		a[i] = II()
		has[a[i]] = true
	}
	p := 0
	for has[p] {
		p++
	}
	Print(p, " ")
	p++
	for i := 1; i < n; i++ {
		for has[p] {
			p++
		}
		if a[i] != a[i-1] {
			Print(a[i-1], " ")
		} else {
			Print(p, " ")
			p++
		}
	}
	Println()
}