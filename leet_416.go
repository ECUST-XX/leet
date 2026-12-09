package main

// todo
func canPartition416(nums []int) bool {
	if len(nums) <= 1 {
		return false
	}

	sum := 0
	big := 0
	for _, v := range nums {
		big = max(big, v)
		sum += v
	}

	target := sum / 2
	if sum%2 == 1 {
		return false
	}
	if big == target {
		return true
	}
	if big > target {
		return false
	}

	dp := make([][]bool, len(nums)+1)
	for k := range dp {
		dp[k] = make([]bool, target+1)
	}

	dp[0][0] = true
	for i := 1; i <= len(nums); i++ {
		for j := 1; j < target+1; j++ {
			dp[i][j] = dp[i-1][j]
			if j >= nums[i-1] && dp[i-1][j-nums[i-1]] {
				dp[i][j] = true
			}
		}

		if dp[i][target] {
			return true
		}
	}

	return false
}

func xcanPartition416(nums []int) bool {
	if len(nums) <= 1 {
		return false
	}

	sum := 0
	big := 0
	for _, v := range nums {
		big = max(big, v)
		sum += v
	}

	target := sum / 2
	if sum%2 == 1 {
		return false
	}
	if big == target {
		return true
	}
	if big > target {
		return false
	}

	dp := make([]bool, target+1)
	dp[0] = true
	for _, num := range nums {
		for j := target; j >= num; j-- {
			dp[j] = dp[j] || dp[j-num]
		}
		if dp[target] {
			return true
		}
	}

	return false
}
