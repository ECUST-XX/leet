package main

import "slices"

func nextGreaterElements(nums []int) []int {
	res := []int{-1}
	st := [][]int{}
	ll := len(nums)
	res = slices.Repeat(res, ll)
	for i := 0; i < ll*2-1; i++ {
		for len(st) > 0 && st[len(st)-1][0] < nums[i%ll] {
			last := st[len(st)-1]
			st = st[:len(st)-1]

			res[last[1]] = nums[i%ll]
		}

		st = append(st, []int{nums[i%ll], i % ll})
	}

	return res
}
