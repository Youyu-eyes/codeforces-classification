// https://codeforces.com/contest/1474/problem/C
// 1700
// 构造

// 思路很简单，由于删除数字和 a 本身的顺序无关，因此将 a 进行排序

// 手玩一下，由于 a[i] > 0，假设选择的两个数是 a[i], a[j], i <= j

// x = a[i] + a[j]，x' = a[j]
// 显然 x 是严格递减的

// 假设现在有 a[i] <= a[j] < a[k]
// 删除 a[i] 和 a[j]，x = a[j]，由于 x 严格递减，接下来不可能再删除 a[k]

// 因此我们每次删除的数中必然包含当前剩余数字中最大的那个

// 由于 n <= 1000，首次删除必然包含 a[2n-1]，因此枚举第一次删除的另一个数
// 然后每次删除最大的元素，a[i] = x - mx，mx 表示剩余数字中最大的那个数字
// 如果存在 a[i] 则删除
// 不存在则不可能实现，退出循环后，枚举第一次删除的下一个数

// 难点是如何实现

// 考虑用值域数组 cnt 存储每个数出现的次数
// 类似计数排序，将 a 进行排序并去重并存储在 sorted 里
// 用 p 指针从 len(sorted)-1 开始向左移动，由于 x 严格递减，每次可选的最大值也单调递减
// p 指针最多移动 2n 次，做到均摊 O(1)

// 每次删除 2 个数，最多执行 n-1 次
// 由于 x >= a[i] 恒成立，因此 x > 0
// 用 x = 0 表示不可以删除

// case 7 是一个我认为很不合理的 case
// 共 t 个测试数据，每个测试数据应该是单独判断是否超时，而不是统一判断，这样不是相当于 leetcode 了吗（bushi）

// 我们需要将 cnt 放在全局进行定义，否则会超时
// 我觉得很扯，t=10^3，n^2 = 10^6，总测试时间 t*n^2 也会超时

// 时间复杂度：O(n^2 + U)，其中 n 表示数组大小，U 表示 a[i] 的值域
// 空间复杂度：O(U)

package main

import (
	"slices"
)

func solve() {
	n := II()
	a := make([]int, 2*n)
	for i := range a {
		a[i] = II()
	}
	for _, x := range a {
		cnt[x]++
	}
	slices.Sort(a)
	sorted := slices.Clone(a)
	sorted = slices.Compact(sorted)
	mx := a[2*n-1]

	remove := make([]int, 0, 2*n)
	del := func(x int) {
		cnt[x]--
		remove = append(remove, x)
	}

	x := mx
	for _, b := range sorted {
		if b == mx && cnt[mx] == 1 {
			x = 0
			break
		}
		del(mx)
		del(b)
		x = mx
		
		p := len(sorted)-1
		for range n-1 {
			for cnt[sorted[p]] == 0 {
				p--
			}
			
			y := sorted[p]
			z := x - y
			del(z)
			del(y)
			if cnt[z] < 0 {
				x = 0
				break
			}
			x = y
		}
		for _, v := range remove {
			cnt[v]++
		}
		if len(remove) == 2*n && x > 0 {
			Println("YES")
			Println(mx+b)
			for i := range n {
				Println(remove[2*i], remove[2*i+1])
			}
			break
		}
		remove = remove[:0]
	}
	if x == 0 {
		Println("NO")
	}
	for _, v := range a {
		cnt[v]--
	}
}