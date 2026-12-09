package main

// todo
func change(amount int, coins []int) int {
	if amount == 0 {
		return 0
	}

	dp := make([]int, amount+1)
	dp[0] = 1
	for _, coin := range coins {
		for i := coin; i <= amount; i++ {
			dp[i] += dp[i-coin]
		}
	}

	return dp[amount]
}
