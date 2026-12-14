// https://codeforces.com/problemset/problem/1393/D
// 2100
// 动态规划

// 题解：https://www.luogu.com.cn/article/27dffyt1

package main

func solve() {
	m, n := II(), II()
	grid := make([][]int, m)
	for i := range m {
		grid[i] = make([]int, n)
		for j := range n {
			grid[i][j] = int(IB()-'a')
		}
	}
	f := make([][]int, m)
	col := make([][]int, m)
	for i := range m {
		f[i] = make([]int, n)
		col[i] = make([]int, n)
		for j := range n {
			f[i][j] = 1
			col[i][j] = 1
		}
	}
	ans := 2*m + n - 2
	for i := 1; i < m; i++ {
		for j := 1; j < n-1; j++ {
			if grid[i-1][j] == grid[i][j] {
				col[i][j] = col[i-1][j] + 1
			}
			if grid[i][j] == grid[i-1][j-1] && grid[i][j] == grid[i-1][j+1] {
				f[i][j] = min(min(f[i-1][j-1], f[i-1][j+1])+2, col[i][j])
			}
			ans += (f[i][j] + 1) >> 1
		}
	}
	Println(ans)
}