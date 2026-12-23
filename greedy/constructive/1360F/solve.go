// https://codeforces.com/contest/1360/problem/F
// 1700
// 构造

// 注意到 n 和 m 非常小，因此大概率是一种枚举而不是贪心
// 且如果第 j 位填出现最多的字母，显然不正确

// 手玩一下，如果第 j 位所有 a[i][j] 都相等，则第 j 位填 a[i][j] 最优
// 否则，我们枚举第 j 位填 a[i][j]，这样的枚举最多 n 次

// 一般的，从左往右看，找到第一个 j 使得 a[i][j] 不全相等，记 start = j
// 如果所有 a[i] 都相等，输出 a[0] 即可

// 否则，枚举 start 填 a[i][start]
// 如果 a[j][start] == a[i][start]，则 a[j][start+1:] 允许有一个字母与答案不同
// 如果 a[j][start] != a[i][start]，则 a[j][start+1:] 需要和 a[i][start+1:] 都相同
// 发现我们可以直接构造答案，由于 start 位置至少一个字符与其余字符不同，则可以构造答案为
// ans = a[j][:start] + a[i][start] + a[j][start+1:]
// 其中 j 表示任意一个下标使得 a[j][start] != a[i][start]
// 然后判断所有字符串和 ans 的汉明距离即可

// 时间复杂度：O(n^2 m)
// 空间复杂度：O(m)，不计算 a 的空间复杂度

package main

func solve() {
	n, m := II(), II()
	a := make([]string, n)
	for i := range n {
		a[i] = IS()
	}
	start := 0
	for ; start < m; start++ {
		i := 1
		for i < n && a[i][start] == a[0][start] {
			i++
		}
		if i < n {
			break
		}
	}
	if start == m {
		Println(a[0])
		return
	}

	for i := range n {
		var ans []byte
		for j := range n {
			if a[j][start] != a[i][start] {
				ans = []byte(a[j])
			}
		}
		ans[start] = a[i][start]
		flag := true
		for j := range n {
			d := 0
			for k := range m {
				if ans[k] != a[j][k] {
					d++
				}
			}
			if d > 1 {
				flag = false
				break
			}
		}
		if flag {
			Println(string(ans))
			return
		}
	}
	Println(-1)
}