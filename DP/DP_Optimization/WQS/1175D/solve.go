// https://codeforces.com/contest/1175/problem/D
// 1900
// WQS 二分做法，另有贪心做法见贪心题单

// 首先先看贪心题单中如何将第 m 个子数组转化为求所有子数组的贡献和

// 思考无约束 DP，显然是最优划分型
// 定义 f[i] 为前 i 个数划分得到的最大价值，则状态转移方程为
// f[i] = max_{j\in [0, i-1]} f[j] + s[n] - s[j]，显然可以用前缀最大值优化至 O(n)
// 选恰好 m 个子数组的最大价值，则可以用 WQS 二分
// 关于 WQS 二分的介绍，见主仓库 readme 文件中的链接
// 然后套板子即可，注意二分上下界

// 时间复杂度：O(nlogU)，其中 n 表示数组长度，U 表示二分值域
// 空间复杂度：O(n)

package main

type pair struct { x, b int }

func solve() {
	n, limit := II(), II()
	s := make([]int, n+1)
	for i := range n {
		a := II()
		s[i+1] = s[i] + a
	}
	dp := func(k int) pair {
		f := make([]pair, n+1)
		mx := pair{0, 0}
		for i := 1; i <= n; i++ {
			f[i].b = mx.b + s[n] - k
			f[i].x = mx.x + 1
			if f[i].b - s[i] > mx.b {
				mx = pair{f[i].x, f[i].b - s[i]}
			}
 		}
		return f[n]
	}
	ans := 0
	var res pair
	left, right := -1_000_000_000_000, 1_000_000_000_000
	for left + 1 < right {
		mid := left + (right - left) >> 1
		res = dp(mid)
		if res.x <= limit {
			ans = mid * limit + res.b
			right = mid
		} else {
			left = mid
		}
	}
	Println(ans)
}

