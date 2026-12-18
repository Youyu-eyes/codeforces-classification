// https://codeforces.com/problemset/problem/1381/A2
// 1600
// 构造

// 每次翻转前缀，则我们可以从右向左修改，这样可以保证下一次翻转前缀，对已经修改的位置不产生影响
// 由于我们每次翻转前缀，因此下一次翻转的前缀是之前操作子前缀
// 可以用一个 todo 懒标记，表示操作次数的奇偶性

// 由于每次我们只会从边缘删除数字，因此只需要维护 [l, r] 表示目前处理的区间
// 如果翻转奇数次，则从左侧删除；否则从右侧删除

// 区间异或的 lazytag，可以学习 01 Lazy线段树

// 记本次区间开头为 first，结尾为 last

// 如果 last = b[i]
// 则我们不进行操作，直接翻转即可

// 如果 last != b[i]
// 我们区间异或后，再翻转，因此 b[i] 对应的是 first
// - 如果 first != b[i]
// - 则区间异或后 first = b[i]，再翻转即可
// - 如果 first = b[i]
// - 则区间异或后 first != b[i]，我们需要先将 first 进行一次翻转，然后再对前 i+1 个数翻转

// 代码实现时，采用了一些数学方法简化了判断分支，可以用 ai 去还原

// 时间复杂度：O(n)
// 空间复杂度：O(1)，不计算输入输出的空间

package main

func solve() {
	n := II()
	a := make([]int, n)
	b := make([]int, n)
	for i := range n {
		a[i] = int(IB()-'0')
	}
	for i := range n {
		b[i] = int(IB()-'0')
	}
	pos := [2]int{0, n-1}
	todo := 0
	ans := make([]int, 0, 2*n)
	for i := n-1; i >= 0; i-- {
		first, last := a[pos[todo]]^todo, a[pos[todo^1]]^todo
		if last != b[i] {
			if first == b[i] {
				ans = append(ans, 1)
			}
			ans = append(ans, i+1)
			todo ^= 1
		}
		pos[0] += todo
		pos[1] += todo - 1
	}
	Print(len(ans))
	for _, x := range ans {
		Print(" ", x)
	}
	Println()
}