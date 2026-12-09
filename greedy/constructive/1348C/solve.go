// https://codeforces.com/problemset/problem/1348/C
// 1600
// 分类讨论+构造，O(n) 做法

// 分类讨论的首要难点是到底分哪几类？
// 我的做法是：通过手玩不同构造方案 反推 代表的字符串类型
// 以下假设 k = 3
// 观察 aaabbbccc 和 aaabbb
// a, a, abbbccc
// ab, ab, ab

// 显然它们的最优分配方式是不一样的
// 如果第一个字符串分配成
// abc, abc, abc
// 显然不如将 b 放到一起
// 此时如果将 c 放到别的 a 后构成 ac
// ab... < ac
// 因此不如将 c 也放置后面，如果有更大的同理

// 也就是说，aaabbbccc 和 aaabbb 的不同分配结果来自于是否有 c 或比 b 更大的字符
// 现在我们有分配方式
// 1. 分配最小的字符为每个 a[i] 的第一个字母，其余字母统一放到 a[0] 之后
// 2. 平均分配第一个字符，平均分配第二个字符

// 对于第二个分配方式，手玩一个 aaaaaabbb
// 显然，构造成 a, a, aaaabbb 比 aab, aab, aab 更优
// 回到了第一种分配方式上
// 根本原因是 a[i] 不能是空串，因此必须对每一个 a 分配一个字母
// 因此，如果最小的字母的数量 cnt[mn] = k，且只有两种字母（第二种字母数量无约束，可以手玩一个用例），用方案 2

// 如果只有一种字母，显然平均分配最优，记为方案 3

// 如果第一种字母不足，abccc
// 最优分配为 acc, b, c
// 构造顺序为先分配第一个字母，此时最大的 a[k-1] 为字符串中第 k 大的字母
// 由于此时在 a[0,k-2] 的后面分配任意的字母都不会改变 a[k-1] 是最大的字符串
// 因此将其他字母随意分配在 a[0,k-2] 后，最大的 a[i] 为 a[k]
// 记为方案四

// 以上是本题的四种方案，讨论顺序为
// cnt[mn] < k：方案四
// cnt[mn] >= k
// - kind = 1：方案三
// - kind = 2 and cnt[mn] = k：方案二
// - else：方案一

// 时间复杂度：O(n)
// 空间复杂度：O(n)


package main

import (
	"strings"
)

func solve() {
	n, k := II(), II()
	cnt := [26]int{}
	i := 26
	kind := 0
	for range n {
		c := IB()
		x := int(c-'a')
		if cnt[x] == 0 {
			kind++
		}
		cnt[x]++
		i = min(i, x)
	}
	
	if cnt[i] < k {
		for ; i < 26; i++ {
			if cnt[i] >= k {
				Println(string(i+'a'))
				return
			}
			k -= cnt[i]
		}
	}

	var ans strings.Builder
	if kind == 1 {
		for range (cnt[i]-1)/k+1 {
			ans.WriteByte(byte(i+'a'))
		}
	} else if kind == 2 && cnt[i] == k {
		ans.WriteByte(byte(i+'a'))
		for i++; i < 26; i++ {
			if cnt[i] > 0 {
				for range (cnt[i]-1)/k+1 {
					ans.WriteByte(byte(i+'a'))
				}
				break
			}
		}
	} else {
		for range cnt[i]-k+1 {
			ans.WriteByte(byte(i+'a'))
		}
		for i++; i < 26; i++ {
			for range cnt[i] {
				ans.WriteByte(byte(i+'a'))
			}
		}
	}
	Println(ans.String())
}