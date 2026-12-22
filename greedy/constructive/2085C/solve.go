// https://codeforces.com/problemset/problem/2085/C
// 1600
// 构造

// x+y = x^y，如果将 x 和 y 看作二进制
// 如果 x>>i&1 和 y>>i&1 有一个是 0
// 则该位相加的结果等于异或结果
// 如果 x>>i&1 和 y>>i&1 都是 1
// 则相加为 0 进 1，异或结果为 0 但不进 1
// 会导致不同
// 因此，对于每一位 i，我们都要使得 x>>i&1 和 y>>i&1 任意一个不为 1
// 有多种构造方法，下面讲简单的一种

// 假设 x < y，则一定存在 k 使得 y+k 是 2^m
// 令 p=2^m > y，则 k = p-y
// 对于 x 而言，由于 x < y，则 x+k < y+k
// x 的 0 对应 y 的 0，x 的 1 也对应 y 的 0

// x = y 时不存在 k

// 时间复杂度：O(logn)
// 空间复杂度：O(1)

package main

func solve() {
	x, y := II(), II()
	if x == y {
		Println(-1)
		return
	}
	mx := max(x, y)
	p := 1
	for p < mx {
		p <<= 1
	}
	Println(p-mx)
}