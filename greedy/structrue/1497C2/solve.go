// https://codeforces.com/problemset/problem/1497/C2
// 1600
// 构造

// 由于 1 和任何数 a 的 lcm 都是 a，填的 1 越多越好讨论
// 假设我们填 k-1 个 1，一个 n-k+1，显然不一定满足
// 假设我们填 k-2 个 1，剩下两个数均分，(n-k+2)/2
// 剩下两个数如果不相等，lcm 可能很大，因此先讨论 n 和 k 同奇偶的情况
// 则 lcm(a[1], a[2], ..., a[k]) = (n-k+2)/2 = (n-k)/2+1
// 由于 k >= 3，因此上式 <= n/2
// 则上式 <= 2*n/2 = n

// 如果 k 和 n 不同奇偶
// 手玩 k = 3 的情况
// 发现 n = 4 的一种可行方案为 1 1 2
// n = 4;  a = 1 1 2
// n = 8;  a = 2 2 4
// n = 12; a = 3 3 6
// 依次类推，n mod 4 = 0 的情况为 n/4, n/4, n/2
// n/2*2 = n

// 由于 k 为奇数，则此时 n 为偶数
// 则剩余的 n mod 4 = 2 恒成立
// 则 (n-2) mod 4 = 0
// 我们可以填一个 2，由于 (n-2) mod 4 = 0，即 (n-2)/2 mod 2 = 0
// 那么 (n-2)/2 和 2 的 lcm 为 (n-2)/2，(n-2)/2*2 < n

// 其余情况都可以向该情况转变，即将前 k-3 个数填 1，剩余的数为 n-k+3
// 由于 n, k 不同奇偶，n-k+3 一定为偶数
// 问题就变成了选 3 个数，和为 n-k+3，可以用上述手玩结论解决

// 时间复杂度：O(n)
// 空间复杂度：O(n)，如果每个情况都单独进行输出，可以做到 O(1) 空间

package main

func solve() {
	n, k := II(), II()
	ans := make([]int, 0, k)
	if n&1 == k&1 {
		for range k-2 {
			ans = append(ans, 1)
		}
		ans = append(ans, (n-k+2)/2, (n-k+2)/2)
	} else {
		for range k-3 {
            ans = append(ans, 1)
        }

        m := n-k+3

        if m%4 == 0 {
            ans = append(ans, m/4, m/4, m/2)
        } else {
            ans = append(ans, 2, (m-2)/2, (m-2)/2)
        }
	}
	for _, x := range ans {
		Print(x, " ")
	}
	Println()
}