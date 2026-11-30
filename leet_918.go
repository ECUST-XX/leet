package main

func maxSubarraySumCircular(nums []int) int {
	res := nums[0]
	for i := 0; i < len(nums); i++ {

		m := nums[i]
		pre := nums[i]
		for j := 1; j < len(nums); j++ {
			p := i + j
			if p >= len(nums) {
				p = i + j - len(nums)
			}
			if pre > 0 {
				pre += nums[p]
			} else {
				pre = nums[p]
			}
			m = max(m, pre)
		}

		res = max(res, m)
	}

	return res
}

func maxSubarraySumCircular918(nums []int) int {
	total := nums[0]
	minSUm := nums[0]
	preMin := nums[0]
	maxSum := nums[0]
	preMax := nums[0]

	for i := 1; i < len(nums); i++ {
		total += nums[i]

		preMax = max(nums[i], preMax+nums[i])
		maxSum = max(maxSum, preMax)

		preMin = min(nums[i], preMin+nums[i])
		minSUm = min(minSUm, preMin)
	}

	if maxSum < 0 {
		return maxSum
	}
	return max(maxSum, total-minSUm)
}
