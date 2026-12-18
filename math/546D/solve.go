// https://codeforces.com/problemset/problem/546/D
// 1700
// 线性筛 + 动态规划

// 很有价值的一个题，可以当作结论记忆
// 对于 n，每次选 x 作为除数且 x 为因子，求次数最大，则 x 为质因子
// 反证法，如果 x 为合数，则必然可以分解成两个及以上质数的积，使得次数变多
// 因此，答案为 n 的质因子指数和
// 由于 n = a!/b! = a * (a-1) * (a-2) * ... * (b+1)
// 定义 omega[i] 表示 i 的质因数指数和
// 答案为 omega[a] + omega[a-1] + omega[a-2] + ... + omega[b+1]
// sum_{i=b+1}^{a} omega[i]

// 假设 x 可以分解成 p * i，其中 p 表示 x 的最小质因数，i = x/p
// 则问题变成了 p, i 的质因数指数和
// 这是规模更小的子问题，可以用动态规划解决

// p 是质数，omega[p] = 1
// omega[x] = omega[i] + 1

// 问题就是如何找到 x 的最小质因子（LPF）
// 可以用欧拉筛线性维护 LPF

// 用刷表法的思想，当前遍历到 i，用 i 和 p 更新所有答案

// 更进一步地，可以用一个前缀和数组存储 omega，记为 pre
// 答案为 pre[a+1] - pre[b+1]
// 慎用，本题无取模，因此可能超出大整数范围

// 复杂度不记录预处理
// 时间复杂度：O(1)
// 空间复杂度：O(1)

package main

var (
	lpf    []int
	primes []int
	omega  []int
	pre    []int
)

func init() {
	lpf = make([]int, MX)
	omega = make([]int, MX)
	for i := 2; i < MX; i++ {
		if lpf[i] == 0 {
			lpf[i] = i
			primes = append(primes, i)
			omega[i] = 1
		}
		for _, p := range primes {
			if p > lpf[i] || i*p >= MX {
				break
			}
			lpf[i*p] = p
			omega[i*p] = omega[i] + 1
		}
	}
	pre = make([]int, MX+1)
	for i, o := range omega {
		pre[i+1] = pre[i] + o
	}
}

func solve() {
	a, b := II(), II()
	Println(pre[a+1] - pre[b+1])
}