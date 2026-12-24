// https://codeforces.com/problemset/problem/1396/B
// 1600
// 博弈论

// 如果 mx > sum/2，显然只要 T 一直选 mx 就可以

// 如果 mx <= sum/2，则讨论 sum 的奇偶性
// 我们将堆 i 的所有石头，和除了堆 i 以外的所有石头一一对应，由于 mx < sum/2
// 每一堆 i 的所有石头，都可以找到除了堆 i 以外的另一块石头对应，吗？
// 如果 sum 是奇数，有一块石头无法对应
// 否则 HL 都能在 T 拿走石头后，拿走对应的另一个石头，由于对应关系排除同一堆，HL 总是能操作的
// 也就是 sum 为奇数，T 赢；否则，HL 赢

// 时间复杂度：O(n)
// 空间复杂度：O(1)

package main

func solve() {
	n := II()
	sum := 0
	mx := 0
	for range n {
		x := II()
		sum += x
		mx = max(mx, x)
	}
	if sum&1 > 0 || mx > sum>>1 {
		Println("T")
	} else {
		Println("HL")
	}
}