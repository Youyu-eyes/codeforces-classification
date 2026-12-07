// https://codeforces.com/problemset/problem/1365/D
// 1700
// 构造 + DFS

// 思考最暴力的做法，将所有罪犯的四周全部封住
// 封闭后从 (m-1, n-1) 跑 DFS，如果所有 G 都能被标记，则合法

// 正确性证明：
// 我们需要证明，这样的做法不会使得好人的路被堵死
// 首先观察到一个路径

// B . . . G
//     .
//     .
// . . . . .
// . . . . .

// 会发现路径分为三个阶段：两个人分别独立的路径，重合的路径，分离的路径
// 考虑只封堵一个格子
// 第三阶段的路径
// - 封堵一条，则坏人一定可以从另一条路径离开
// - 如果封堵两条，好人不能离开
// 如果封堵第二阶段，则好人不能离开
// 因此只有封堵第一阶段中 B 的独立路径
// 这个讨论是充要的，因为所有构造的路径都是 第一阶段 + 循环（第二阶段和第三阶段）

// 考虑封堵 B 相邻的格子
// - 如果这个格子是一个 G 的必要路径，则根据上述讨论，B 和 G 没有第一阶段路径，不可能实现，不会修改答案
// - 如果这个格子不是必要路径，则如果封堵该格子，也不会对答案造成影响

// 或者贪心地想，根据上述讨论，封堵的格子离 B 越近越好

// 时间复杂度：O(mn)
// 空间复杂度：O(mn)

// todo：思考题：所有合法方案中，额外建造墙壁最少的数量

package main

var DIRS = [][]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func solve() {
	m, n := II(), II()
	grid := make([][]byte, m)
	for i := range m {
		grid[i] = make([]byte, n)
		for j := range n {
			grid[i][j] = IB()
		}
	}
	for i, row := range grid {
		for j, c := range row {
			if c != 'B' {
				continue
			}
			for _, dir := range DIRS {
				x, y := i + dir[0], j + dir[1]
				if x >= 0 && x < m && y >= 0 && y < n {
					if grid[x][y] == 'G' {
						Println("No")
						return
					}
					if grid[x][y] == '.' {
						grid[x][y] = '#'
					}
				}
			}
		}
	}
	vis := make([][]bool, m)
	for i := range m {
		vis[i] = make([]bool, n)
	}
	var dfs func(int, int)
	dfs = func(i, j int) {
		if i < 0 || i == m || j < 0 || j == n || vis[i][j] || grid[i][j] == '#' {
			return
		}
		vis[i][j] = true
		for _, dir := range DIRS {
			x, y := i + dir[0], j + dir[1]
			dfs(x, y)
		}
	}
	dfs(m-1, n-1)
	for i, row := range grid {
		for j, c := range row {
			if c == 'G' && !vis[i][j] {
				Println("No")
				return
			}
		}
	}
	Println("Yes")
}