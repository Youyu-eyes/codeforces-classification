// https://codeforces.com/problemset/problem/1327/C
// 1600
// 构造

// 近期最简单的题 2026/12/13
// 观察到 2mn 是很宽的限制，mn 次可以使 (0, 0) 棋子遍历一次棋盘
// 那么如果我们能将所有棋子放到 (0, 0)，然后通过「蛇形」遍历所有的格子即可
// 将所有棋子放到 (0, 0)，可以通过 m+n-2 次解决，所有棋子左移 m-1，上移 n-1

// 最小能够保证有答案的操作次数是 m + n + mn - 3 次，多的 -1 是最后蛇形到 (m-1, n-1) 时不需要向下走
// 代码为了方便，没有特判最后一行，但是约束很宽松

// 时间复杂度：O(mn)
// 空间复杂度：O(1)

package main

func solve() {
	m, n, _ := II(), II(), II()
	Println(m+n-2+m*n)
	for range m-1 {
		Print("U")
	}
	for range n-1 {
		Print("L")
	}
	for i := range m {
		for range n-1 {
			if i&1 > 0 {
				Print("L")
			} else {
				Print("R")
			}
		}
		Print("D")
	}
}