package main

func findKthLargest215(nums []int, k int) int {
	ll := len(nums)
	for i := ll/2 - 1; i >= 0; i-- {
		siftSmallDown215(nums, i, ll)
	}

	for i := ll - 1; i >= ll-k+1; i-- {
		nums[i], nums[0] = nums[0], nums[i]
		siftSmallDown215(nums, 0, i)
	}

	return nums[0]
}

func siftSmallDown215(nums []int, i, n int) {
	for {
		l := 2*i + 1
		r := l + 1

		if n <= l {
			return
		}

		maxKey := i
		if nums[i] < nums[l] {
			maxKey = l
		}
		if r < n && nums[r] > nums[maxKey] {
			maxKey = r
		}

		if i == maxKey {
			return
		}

		nums[maxKey], nums[i] = nums[i], nums[maxKey]
		i = maxKey
	}
}

func xfindKthLargest215(nums []int, k int) int {
	hp := nums[:k]

	for i := k/2 - 1; i >= 0; i-- {
		siftBigDown215(hp, i, k)
	}

	for i := k; i < len(nums); i++ {
		if nums[i] > hp[0] {
			nums[i], hp[0] = hp[0], nums[i]
			siftBigDown215(hp, 0, k)
		}
	}

	return nums[0]
}

func siftBigDown215(nums []int, i, n int) {
	for {
		l := 2*i + 1
		r := l + 1

		if l >= n {
			return
		}

		t := i
		if nums[l] < nums[i] {
			t = l
		}

		if r < n && nums[r] < nums[t] {
			t = r
		}

		if t == i {
			return
		}

		nums[t], nums[i] = nums[i], nums[t]
		i = t
	}

}
