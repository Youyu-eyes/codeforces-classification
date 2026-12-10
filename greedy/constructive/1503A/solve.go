// https://codeforces.com/problemset/problem/1503/A
// 1600
// 贪心 + 构造 + 合法括号子序列

// 首先，合法子序列开头为 (，结尾为 )
// 因此 s[0] 和 s[n-1] 都要为 1
// 其次，由于 0 位置括号不同，则
// 如果 0 的数量为奇数，则两个子序列构造出来必然有一个多 (，另一个多 )
// 而由于 1 位置括号相同，则两个子序列的两种括号总数不同，不合法
// 因此，0 和 1 的数量为偶数

// 对于合法括号子序列，要求为
// 前缀括号中，左括号数量 >= 右括号数量
// 最终括号数量相同

// 贪心地想，对于所有 1，前半部分填 (，右半部分填 )
// 对于所有的 0，如果连续两个 0 都填 (，则另一个子序列必然填 )，会出现右括号过多
// 故对于所有的 0，左右括号交替填，这样可以保证前偶数个 0 位置括号消除

// 时间复杂度：O(n)
// 空间复杂度：O(n)

package main

import (
	"strings"
)

func solve() {
	n := II()
	s := make([]byte, n)
	sum := 0
	for i := range n {
		s[i] = IB()
		sum += int(s[i] - '0')
	}
	if s[0] != '1' || s[n-1] != '1' || sum & 1 > 0 {
		Println("No")
		return
	}
	sum >>= 1
	k := 0
	ans := [2]strings.Builder{}
	for i := range 2 {
		ans[i].Grow(n)
	}
	for _, c := range s {
		if c == '1' {
			if sum > 0 {
				ans[0].WriteByte('(')
				ans[1].WriteByte('(')
				sum--
			} else {
				ans[0].WriteByte(')')
				ans[1].WriteByte(')')
			}
		} else {
			ans[k].WriteByte('(')
			ans[k^1].WriteByte(')')
			k ^= 1
		}
	}
	Println("YES")
	Println(ans[0].String())
	Println(ans[1].String())
}