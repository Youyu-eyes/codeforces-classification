// https://codeforces.com/problemset/problem/1980/E
// 1600
// 构造 + 排序

// 思考两个拥有相同元素的一维数组，如何判断两个数组是否相同？
// 显然，如果两个数组排序后如果相同，则两个数组相同
// 思考这个矩阵应该怎么排序

// 一个重要的观察：任意交换行列，只是对每一行/列中的元素进行重新排列，并不改变原先在本行中的元素
// 比如第一行与第二行交换，第一行的元素不发生改变
// 交换第一列和第二列，对于第一行来说相当于交换第一个和第二个元素
// 原来在同一行/列的数，经过若干次交换后，仍然在同一行/列

// 首先定位 1，将 1 放到 (0, 0)
// 其次，将所有行按照第一列的数进行排序
// 然后，将所有列按照第一行的数进行排序

// 时间复杂度：O(mn * log(max(m, n)))
// 空间复杂度：O(mn)，原地排序相当复杂

package main

import (
	"slices"
)

func solve() {
	m, n := II(), II()
	a := make([][]int, m)
	b := make([][]int, m)
	for i := range m {
		a[i] = make([]int, n)
		for j := range n {
			a[i][j] = II()
		}
	}
	for i := range m {
		b[i] = make([]int, n)
		for j := range n {
			b[i][j] = II()
		}
	}
	sort := func(grid [][]int) [][]int {
	    r, c := 0, 0
		for i := range m {
			for j := range n {
				if grid[i][j] == 1 {
					r, c = i, j
					break
				}
			}
		}
		grid[0], grid[r] = grid[r], grid[0]
		for i := range m {
			grid[i][0], grid[i][c] = grid[i][c], grid[i][0]
		}

		orderR := make([]int, m)
		for i := range m {
			orderR[i] = i
		}
		slices.SortFunc(orderR, func(a, b int) int {
			return grid[a][0] - grid[b][0]
		})
		cur := make([][]int, m)
		for i := range m {
			cur[i] = grid[orderR[i]]
		}
		orderC := make([]int, n)
		for j := range n {
			orderC[j] = j
		}
		slices.SortFunc(orderC, func(a, b int) int {
			return cur[0][a] - cur[0][b]
		})
		res := make([][]int, m)
		for i := range m {
			res[i] = make([]int, n)
			for j := range n {
				res[i][j] = cur[i][orderC[j]]
			}
		}
		return res
	}
	a = sort(a)
	b = sort(b)
	for i := range m {
		for j := range n {
			if a[i][j] != b[i][j] {
				Println("NO")
				return
			}
		}
	}
	Println("YES")
}