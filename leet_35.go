package main

func searchInsert35(nums []int, target int) int {
	return search35(nums, 0, len(nums)-1, target)
}

func search35(nums []int, s, e int, target int) int {
	if e-s == 1 || s >= e {
		if nums[s] >= target {
			return s
		}
		if nums[e] < target {
			return e + 1
		}

		return e
	}

	mid := (s + e) / 2
	if nums[mid] == target {
		return mid
	}

	if nums[mid] > target {
		return search35(nums, s, mid, target)
	} else {
		return search35(nums, mid, e, target)
	}

}
