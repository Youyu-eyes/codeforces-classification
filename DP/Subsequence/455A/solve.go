// https://codeforces.com/problemset/problem/455/A
// 1400
// 贪心 + 打家劫舍

// 对于一个值 a[k] 来说，如果取 a[k]，删除了 a[k]-1, a[k]+1，则数组中再取其余的 a[k]，代价为 0
// 因此贪心地想，将所有 a[k] 取完最优

// 假设值域上数组 cnt 存储每个数的出现次数
// 问题是 [0,mx] 选数最优和，对于最后一个数 mx 选或不选
// 不选，则 mx-1 可选，问题变成 [0,mx-1] 选数的最优和
// 选，则 mx-1 不可选，问题变成 [0,mx-2] 选数的最优和

// 定义 f[i] = [0,i] 选数最大和，根据上述讨论，状态转移方程为
// f[i] = max(f[i-1], f[i-2] + i*cnt[i])

// 递归出口：i < 0 时为 0，下标偏移两位
// 代码实现时，采用空间优化，由于 cnt 数组存在，不改变复杂度

// 时间复杂度：O(U)，其中 U 表示值域，如果 U <= 10^9，则离散化，复杂度为 O(nlogn)，瓶颈在排序上
// 空间复杂度：O(U)

// 注：相邻不选，打家劫舍

package main

func solve() {
	n := II()
	mx := 0
	nums := make([]int, n)
	for i := range n {
		nums[i] = II()
		mx = max(mx, nums[i])
	}
	cnt := make([]int, mx+1)
	for _, x := range nums {
		cnt[x]++
	}
	f0, f1 := 0, 0
	var f2 int
	for i, v := range cnt {
		f2 = max(f1, f0 + i*v)
		f0, f1 = f1, f2
	}
	Println(f2)
}