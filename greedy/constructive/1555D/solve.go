// https://codeforces.com/problemset/problem/1555/D
// 1600
// 构造

// 由于只有 a b c，长度为 2 的回文串为 aa, bb, cc
// 长度为 3 的回文串为 aba，aca 等等
// 显然，如果 ab + a/b 会构成回文串，只能构成 abc
// bc + b/c 都会构成回文串，只能构成 bca
// 因此是一个周期字符串

// 举例 abc 的排列，t 为 abc 的重复子串
// s[i] != t[i%3] 标记 a[i] 为 1，否则为 0
// 问题为 a[l,r] 的和
// 这可以用前缀和 O(1) 求出

// 时间复杂度：O(k!*n)，其中 n 表示数组长度，k 表示循环周期
// 空间复杂度：O(k!*n)

package main

func solve() {
	n, m := II(), II()
	s := IS()
	t := []string{"abc", "acb", "bac", "bca", "cab", "cba"}
	pre := make([][]int, len(t))
	for cur := range len(t) {
		pre[cur] = make([]int, n+1)
		for i := range n {
			pre[cur][i+1] = pre[cur][i]
			if s[i] != t[cur][i%3] {
				pre[cur][i+1]++
			}
		}
	}
	for range m {
		l, r := II()-1, II()-1
		mn := inf
		for cur := range len(t) {
			mn = min(mn, pre[cur][r+1] - pre[cur][l])
		}
		Println(mn)
	}
}