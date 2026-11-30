package main

func searchRange34(nums []int, target int) []int {
	res := []int{-1, -1}
	if len(nums) == 0 {
		return res
	}

	ll := len(nums)
	if nums[0] == target {
		res[0] = 0
	}
	if nums[ll-1] == target {
		res[1] = ll - 1
	}

	if res[0] != -1 && res[1] != -1 {
		return res
	}

	if res[0] == -1 {
		s := 0
		e := ll - 1

		for s <= e {
			mid := (s + e) / 2

			if nums[mid] > target {
				e = mid - 1
			} else if nums[mid] < target {
				s = mid + 1
			} else {
				if mid != 0 && nums[mid-1] < nums[mid] {
					res[0] = mid
					break
				} else {
					e = mid - 1
				}
			}

		}

		if res[0] == -1 {
			return res
		}
	}

	if res[1] == -1 {
		s := 0
		e := ll - 1

		for s <= e {
			mid := (s + e) / 2
	 
			if nums[mid] > target {
				e = mid - 1
			} else if nums[mid] < target {
				s = mid + 1
			} else {
				if mid != ll-1 && nums[mid+1] > nums[mid] {
					res[1] = mid
					break
				} else {
					s = mid + 1
				}
			}

		}

		if res[1] == -1 {
			return res
		}
	}

	return res

}
