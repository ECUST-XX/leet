package main

// todo
func search33(nums []int, target int) int {
	if len(nums) == 1 {
		if nums[0] == target {
			return 0
		}
		return -1
	}

	s := 0
	e := len(nums) - 1

	for s <= e {
		mid := (s + e) / 2

		if nums[mid] == target {
			return mid
		}
		if nums[s] <= nums[mid] {
			if nums[s] <= target && target <= nums[mid] {
				e = mid - 1
			} else {
				s = mid + 1
			}
		} else {
			if nums[mid] <= target && target <= nums[e] {
				s = mid + 1
			} else {
				e = mid - 1
			}
		}

	}

	return -1
}
