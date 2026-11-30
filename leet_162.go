package main

import "math"

func findPeakElement(nums []int) int {
	if len(nums) == 1 {
		return 0
	}
	m := math.MinInt32
	nums = append([]int{m}, nums...)
	nums = append(nums, m)

	s := 0
	e := len(nums) - 1

	for s <= e {
		mid := (s + e) / 2

		if mid == 0 {
			s = mid + 1
			continue
		}
		if mid == (len(nums) - 1) {
			e = mid - 1
			continue
		}
		if nums[mid] > nums[mid-1] && nums[mid] > nums[mid+1] {
			return mid - 1
		} else if nums[mid] > nums[mid-1] && nums[mid+1] > nums[mid] {
			s = mid + 1
		} else {
			e = mid - 1
		}
	}

	return s
}
