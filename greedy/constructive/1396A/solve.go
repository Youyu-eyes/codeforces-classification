// https://codeforces.com/problemset/problem/1396/A
// 1600
// 构造

// 关键点是 3 次操作一定可以结束
// 假设 a[i]，操作 3 次本质上是使得 3 个数之和为 0
// a[i] - n*a[i] + (n-1)*a[i] = 0
// 构造第一次 a[i][1] = 0
// 构造第二次 a[i][2] = -n * a[i]
// 构造第三次 a[i][3] = (n-1) * a[i]

// 第二次选择整个数组，第三次选择 (n-1) 长度的数组
// 构造时，第三次选择 [1, n-1]，因此需要提前将 a[0] => 0
// 第一次可以选 a[0][1] = -a[0]，只选择 [0, 0] 区间
// 第二次 a[0][2] = 0，其余 a[i][2] = -n * a[i] 即可

// 时间复杂度：O(n)
// 空间复杂度：O(n)

package main

func solve() {
	n := II()
	a := make([]int, n)
	for i := range n {
		a[i] = II()
	}
	if n == 1 {
		Println(1, 1)
		Println(0)
		Println(1, 1)
		Println(0)
		Println(1, 1)
		Println(-a[0])
		return
	}
	Println(1, 1)
	Println(-a[0])
	Println(1, n)
	Print(0, " ")
	for i := 1; i < n; i++ {
		Print(-n*a[i], " ")
	}
	Println()
	Println(2, n)
	for i := 1; i < n; i++ {
		Print((n-1)*a[i], " ")
	}
}