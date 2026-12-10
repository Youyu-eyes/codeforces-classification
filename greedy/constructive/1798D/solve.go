// https://codeforces.com/problemset/problem/1798/D
// 1600
// 构造

// 本题的关键在于如何充分使用和为 0 的条件
// 有简单的想法是将正负数分开
// 假设正数 a 个，负数 b 个
// 问题就是将 a 个正数分成 b 段，问如何使绝对差最小
// 但是无论如何构造，发现无法充分使用和为 0 的条件

// abs(a[l] + a[l+1] + ... + a[r]) < mx - mn
// abs(s[r+1] - s[l]) < mx - mn
// 展开绝对值
// mn - mx < s[r+1] - s[l] < 0
//       0 < s[r+1] - s[l] < mx - mn
// 如果我们能保证 s 的最大值 s_max < mx，s 的最小值 s_min > mn
// 即 mn < s < mx，则上述式子一定满足
// 问题就变成了如何从左向右填数，使得 s 前缀和在 mn 和 mx 之间
// 分类讨论 s 和 0 的关系

// s >= 0
// 则我们取一个负数 a 使得 s 减小
// 而由于 a >= mn
// s + a >= mn 成立
// 假设此时 s < mx
// s + a < mx
// 因此 mn <= s+a < mx

// s < 0
// 则我们取一个正数 a 使得 s 增加
// 而由于 a <= mx
// s + a < mx
// 假设此时 s > mn
// s + a > mn
// 因此 mn < s+a < mx

// 上述可以通过数学归纳法进一步证明
// 由于 s+a 取不到 mx，因此 s 的极差为 mx-1-mn < mx-mn

// 由于所有数的和为 0
// 因此当 s < 0 时，数组中一定存在正数使得最终的 s = 0
// 反之同理
// 0 放在最后处理，不影响答案
// 根据上述推论，只有当数组中全为 0 时，不存在答案

// 时间复杂度：O(n)
// 空间复杂度：O(n)

package main

func solve() () {
    n := II()
    pos, neg := []int{}, []int{}
    mx, mn := 0, inf

    for range n {
		x := II()
        if x > 0 {
            pos = append(pos, x)
        } else if x < 0 {
            neg = append(neg, x)
        }
        mx = max(mx, x)
        mn = min(mn, x)
    }

    if mx == mn {
        Println("No")
		return
    }
	Println("Yes")

    ans := make([]int, 0, n)
    s := 0
    i, j := 0, 0

    for i < len(pos) || j < len(neg) {
        if s <= 0 && i < len(pos) {
            x := pos[i]
            i++
            ans = append(ans, x)
            s += x
        } else {
            x := neg[j]
            j++
            ans = append(ans, x)
            s += x
        }
    }

    ans = append(ans, make([]int, n-len(ans))...)

    for _, x := range ans {
		Print(x, " ")
	}
	Println()
}