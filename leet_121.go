package main

func maxProfit121(prices []int) int {
	r := 0
	minval:=prices[0]
	for i := 0; i < len(prices); i++ {
		if minval>prices[i]{
			minval=prices[i]
		}else{
			r=max(r,prices[i]-minval)
		}
	}

	return r
}
