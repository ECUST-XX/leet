package main

import (
	"slices"
	"sort"
)

func maxSlidingWindow(nums []int, k int) []int {
	hp := [][]int{}

	for i := 0; i < k; i++ {
		hp = append(hp, []int{nums[i], i})
		siftBigUp239(hp, i)
	}

	res := []int{hp[0][0]}
	for i := k; i < len(nums); i++ {
		hp = append(hp, []int{nums[i], i})
		siftBigUp239(hp, len(hp)-1)

		for hp[0][1] <= i-k {
			ll := len(hp)
			hp[0], hp[ll-1] = hp[ll-1], hp[0]
			siftSmallDown239(hp, 0, ll-1)
			hp = hp[:ll-1]
		}

		res = append(res, hp[0][0])
	}

	return res
}

func siftSmallDown239(hp [][]int, i, n int) {
	for {
		l := 2*i + 1
		r := l + 1
		t := i

		if l >= n {
			return
		}
		if hp[l][0] > hp[t][0] {
			t = l
		}
		if r < n && hp[r][0] > hp[t][0] {
			t = r
		}

		if t == i {
			return
		}

		hp[i], hp[t] = hp[t], hp[i]
		i = t
	}
}

func siftBigUp239(hp [][]int, i int) {
	for {
		f := (i - 1) / 2

		if f == i {
			return
		}

		if hp[f][0] < hp[i][0] {
			hp[i], hp[f] = hp[f], hp[i]
		}

		i = f
	}
}

// 二分法会超时
func maxSlidingWindow239(nums []int, k int) []int {
	win := append([]int{}, nums[:k]...)
	sort.Ints(win)

	res := []int{win[k-1]}
	for i := k; i < len(nums); i++ {
		l := sort.SearchInts(win, nums[i-k])
		n1 := slices.Delete(win,l,l+1)

		r := sort.SearchInts(n1, nums[i])
		win = slices.Insert(n1,r,nums[i])

		res = append(res, win[k-1])
	}

	return res
}
