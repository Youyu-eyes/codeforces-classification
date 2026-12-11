// https://codeforces.com/problemset/problem/1516/C
// 1700
// 构造 + 0-1 背包

// 令 sum 为 a 数组的和，如果 sum 为奇数，则不可能划分，不需要删除数
// 否则问题变成了：在 a 中选和为 sum/2 的数，每个数只能选一次，是否存在这样的方式
// 这是 0-1 背包问题，我们可以用动态规划判断是否存在

// f[i][j] 表示最后一个数 i 处理完成后，当前共选了 j 单位的价值
// if j < nums[i]: f[i][j] = f[i-1][j]
//           else: f[i][j] = f[i-1][j] | f[i-1][j-nums[i]]
// 代码实现时，用一个数进行空间优化

// 如果可以，那么我们需要删除哪个数？
// 显然，因为 sum 为偶数，如果删除一个奇数，剩下的数和为奇数，则满足不可分割
// 如果没有奇数呢？
// 那么 sum/2 也为偶数

// 由于所有数字 a[i]/2，分出的两组数之和变成了 sum/4
// 那么再从 a 中找出奇数
// 否则再除二，继续寻找

// 复杂度优化：如果不停除二，遍历 a 找奇数，则复杂度为 O(nlogm)，其中 n 表示数组长度，m 表示数组中 lowbit 最小的数
// 因为一个非 0 的数一定有 lowbit
// 由于 lowbit 可以通过位运算手段 O(1) 地计算，实际上，我们可以直接找 a 中 lowbit 最小的数

// 时间复杂度：O(n^2 U)，其中 n 表示数组长度，U 表示值域大小，更严谨地，0-1 背包复杂度为 O(n \Sigma)，其中 \Sigma 表示数组和
// 空间复杂度：O(nU)，同理，更严谨地为 O(\Sigma)

package main

func solve() {
	n := II()
	a := make([]int, n)
	sum := 0
	for i := range n {
		a[i] = II()
		sum += a[i]
	}
	if sum&1 > 0 {
		Println(0)
		return
	}
	f := make([]int, sum/2+1)
	f[0] = 1
	for i := range n {
		for j := sum/2; j >= a[i]; j-- {
			f[j] |= f[j-a[i]]
		}
	}
	if f[sum/2] == 0 {
		Println(0)
		return
	}
	Println(1)
	ans, minBit := 0, inf
	for i, x := range a {
		if x&-x < minBit {
			minBit = x&-x
			ans = i+1
		}
	}
	Println(ans)
}