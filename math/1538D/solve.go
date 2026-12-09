// https://codeforces.com/problemset/problem/1538/D
// 1700
// 基础数论

// 题目不难想，难点是复杂度计算
// 显然，要将 a, b 变成同一个数，最近的数是 g = gcd(a, b)

// 如果 a = b，题目要求 c > 1，因此至少需要 2 步使 a, b 相等
// 否则
// - 如果 a = g，将 b 变成 a 只需要一步，b = g 同理
// - 如果 a != g 且 b != g，那么至少需要 2 步使 a, b 相等

// 因此分类讨论 k = 1 和 k > 1 的情况
// 如果 k = 1，只有当 a != b and (a == g or b == g) 时，可以一步解决，否则至少两步
// 如果 k > 1，则一定可以走到 g，关键是是否有足够的步数支撑 a, b 走到 1
// 将 a 变成 1 所需的最大步数，显然每次取 c 为 a 的质因子时最优
// - 否则 c 为合数，则一定可以拆成 2 个以上的质数作为分母
// 记 cal(a) 为 a 分解质因数后，质因子指数之和，则
// 如果 k <= cal(a) + cal(b)，就可以实现，否则不行

// 以上思路还算好想，关键是如何分解质因数和计算复杂度
// 传统预处理 lpf 是不适用的，本题值域已经到 10^9
// 如果暴力地枚举 [2, sqrt(U)]，也不失为一种方法
// 但是本题 t 个样例一起计算，sqrt(U) 的复杂度卡常

// 实际上，我们并不需要枚举 [2, sqrt(U)] 的所有数
// 只需要枚举质数即可
// 可以组略估计，质因子个数不会超过 log((sqrt(U))) 个

// 埃氏筛预处理 [2, sqrt(U)] 的指数，需要 sqrt(U)log(sqrt(U)) 的时间
// 单组分解质因数时间为 O(sqrt(a)/log a + sqrt(b)/log b)

// 时间复杂度：O(log min(a,b) + sqrt(a)/log a + sqrt(b)/log b)
// 所有测试用例复杂度为 O(sqrt(U)log(sqrt(u)) + t*time)，其中 U 表示值域，t 表示测试组数，time 表示单组测试时间
// 空间复杂度：O(1)，不计算预处理空间，否则为 O(n)

package main

var (
	isPrime []bool
	primes     []int
)

func init() {
	// 0. 初始化
	isPrime = make([]bool, MX)

	// 1. 埃氏筛
	for i := range isPrime {
		isPrime[i] = true
	}
	isPrime[0], isPrime[1] = false, false
	for i := 2; i < MX; i++ {
		if isPrime[i] {
			primes = append(primes, i)
			for j := i * i; j < MX; j += i {
				isPrime[j] = false
			}
		}
	}
}

func solve() {
	a, b, k := II(), II(), II()
	g := gcd(a, b)
	if k == 1 {
		if a != g && b != g || a == g && b == g {
			Println("NO")
		} else {
			Println("YES")
		}
		return
	}
	primeFactor := func(x int) (res int) {
		for _, i := range primes {
			if i*i > x {
				break
			}
			for x%i == 0 {
				res++
				x /= i
			}
		}
		if x > 1 {
			res++
		}
		return res
	}
	if k <= primeFactor(a) + primeFactor(b) {
		Println("YES")
	} else {
		Println("NO")
	}
}