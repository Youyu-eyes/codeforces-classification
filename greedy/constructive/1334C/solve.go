// https://codeforces.com/problemset/problem/1334/C
// 1600
// 构造+数学+贪心

// 思考 a[i-1] 被引爆后，a[i] 需要的子弹数量
// c[i] = max(0, a[i] - b[i-1]) 表示 a[i] 需要的子弹数量

// 首先我们需要击毙一个怪物 i
// 对于 j != i+1，如果下一个击毙 a[j] 而不是 a[i+1] 的话
// a[j] 会浪费被 a[j-1] 爆炸带来的节省的子弹
// 因此贪心地想，击毙一个怪物后，循环连续击毙最优
// > 用下面的数学公式也可以解释
// 问题就变成了，一开始击毙谁

// 不知道就把全部人的式子列出来，令以 i 开始击毙的开销为 d[i]
// d[0]   = a[0] + c[1] + c[2] + ... + c[n-1]
// d[1]   = a[1] + c[0] + c[2] + ... + c[n-1]
// d[2]   = a[2] + c[0] + c[1] + ... + c[n-1]
// ...
// d[n-1] = a[n-1] + c[0] + c[1] + ... + c[n-2]

// 发现式子中就是将 c[i] 换成 a[i]
// 令 sum = c[0] + c[1] + ... + c[n-1]
// d[0] = sum + a[0] - c[0]
// d[1] = sum + a[1] - c[1]
// ...
// 因此，比较 a[i]-c[i]，最小的记为 mn
// 答案为 sum + mn

// 时间复杂度：O(n)，其中 n 表示数组长度
// 空间复杂度：O(1)，不计算 a 和 b 的空间，只计算额外空间

package main

func solve() {
	n := II()
	a := make([]int, n)
	b := make([]int, n)
	for i := range n {
		a[i] = II()
		b[i] = II()
	}
	ans := 0
	mn := inf
	for i := range n {
		c := max(a[i] - b[(i-1+n)%n], 0)
		ans += c
		mn = min(mn, a[i] - c)
	}
	Println(ans+mn)
}