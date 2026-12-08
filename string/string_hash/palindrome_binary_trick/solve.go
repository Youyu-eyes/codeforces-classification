// 字符串哈希 + 二分 判断最长回文串
// 给定一个长度为 n 字符串 s，再给定一些区间，每次操作可以将一个字符更改成另一个字符，求将区间 s[l, r] 变成回文串的最小操作次数

// 暂时没有想到 O(n) 的确定性做法
// 二分回文半径 + 字符串哈希可以做到 O(nlogn)

package main

import (
	"slices"
)

func solve() {
	n, m := II(), II()
	s := make([]byte, n)
	for i := range n {
		s[i] = IB()
	}
	forward := newDoubleHash(s)
	slices.Reverse(s)
	reverse := newDoubleHash(s)
	var left, right int

	checkPalind := func(l, r int) bool {
		hf := forward.getHash(l, r)
		hr := reverse.getHash(n-1-r, n-1-l)
		return hf == hr
	}
	checkPreSuf := func(preL, preR, sufL, sufR int) bool {
		hPre := forward.getHash(preL, preR)
		hSuf := reverse.getHash(n-1-sufR, n-1-sufL)
		return hPre == hSuf
	}

	for range m {
		l, r := II()-1, II()-1
		left, right = -1, (l+r)/2 - l + 2
		for left + 1 < right {
			mid := (left + right) >> 1
			if checkPalind((l+r)/2 - mid + 1, (l+r+1)/2 + mid - 1) {
				left = mid
			} else {
				right = mid
			}
		}
		pr := left
		left, right = -1, (l+r)/2 - pr + 1 - l
		for left + 1 < right {
			mid := (left + right) >> 1
			if checkPreSuf(l, l+mid-1, r-mid+1, r) {
				left = mid
			} else {
				right = mid
			}
		}
		need := (l+r)/2 - l + 1 - pr - left
		Println(need)
	}
}

type integerHash interface {
	~int | ~int64 | ~byte | ~rune
}

const (
	base1 = 1_000_000_021
	mod1  = 1_000_000_007
	base2 = 1_000_000_033
	mod2  = 1_000_000_009
)

type doubleHash struct {
	pref1, pref2 []int
	pow1, pow2   []int
}

type hashVal struct {
	h1 int
	h2 int
}

// 字符串双哈希模板
// 支持 int，byte，rune 类型
// O(1) 时间返回任意子数组的双哈希值 hashVal

// 可以用于判断两个不同字符串的子串是否相等

func newDoubleHash[T integerHash](arr []T) *doubleHash {
	n := len(arr)
	h := &doubleHash{
		pref1: make([]int, n+1),
		pref2: make([]int, n+1),
		pow1:  make([]int, n+1),
		pow2:  make([]int, n+1),
	}
	h.pow1[0], h.pow2[0] = 1, 1

	for i, val := range arr {
		v := int(val)

		h.pow1[i+1] = h.pow1[i] * base1 % mod1
		h.pow2[i+1] = h.pow2[i] * base2 % mod2

		h.pref1[i+1] = (h.pref1[i]*base1 + v) % mod1
		h.pref2[i+1] = (h.pref2[i]*base2 + v) % mod2
	}
	return h
}

func (h *doubleHash) getHash(l, r int) hashVal {
	if l > r || l < 0 || r >= len(h.pref1)-1 {
		return hashVal{-1, -1}
	}
	length := r - l + 1
	
	hash1 := (h.pref1[r+1] - h.pref1[l]*h.pow1[length]) % mod1
	if hash1 < 0 {
		hash1 += mod1
	}

	hash2 := (h.pref2[r+1] - h.pref2[l]*h.pow2[length]) % mod2
	if hash2 < 0 {
		hash2 += mod2
	}
	
	return hashVal{hash1, hash2}
}