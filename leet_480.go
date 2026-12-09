package main

import (
	"sort"
)

// todo
func medianSlidingWindow(nums []int, k int) []float64 {
	ll := len(nums)
	win := append([]int{}, nums[:k]...)
	sort.Ints(win)

	res := []float64{}
	if k%2 == 0 {
		res = append(res, float64(win[k/2-1]+win[k/2])/2)
	} else {
		res = append(res, float64(win[k/2]))
	}

	for i := 0; i < ll-k; i++ {
		win = DelNum(nums[i], win)
		win = AddNum(nums[i+k], win)
		if k%2 == 0 {
			res = append(res, float64(win[k/2-1]+win[k/2])/2)
		} else {
			res = append(res, float64(win[k/2]))
		}
	}

	return res
}

func AddNum(n int, win []int) []int {
	// 找到第一个 >= n 的位置
	pos := sort.SearchInts(win, n)

	// 先扩容一位，再把 pos 及之后的元素右移
	win = append(win, 0)
	copy(win[pos+1:], win[pos:])
	win[pos] = n

	return win
}

func DelNum(n int, win []int) []int {
	ll := len(win)

	i := 0
	j := ll - 1
	for {
		mid := (i + j) / 2
		if win[mid] == n {
			return append(win[:mid], win[mid+1:]...)
		}

		if win[mid] > n {
			j = mid - 1
		} else {
			i = mid + 1
		}
	}
}
