package main

func findMin153(nums []int) int {
	ll := len(nums)
	if ll == 1 {
		return nums[0]
	}
	if nums[0] < nums[ll-1] {
		return nums[0]
	}

	s := 0
	e := ll - 1
	res := nums[0]
	for s <= e {
		mid := (s + e) / 2

		if nums[s] < nums[mid] {
			res = min(nums[e], nums[s], nums[mid], res)
			s = mid + 1
		} else {
			res = min(res, nums[s], nums[mid], nums[e])
			e = mid - 1
		}

	}

	return res
}
