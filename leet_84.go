package main

// todo
func largestRectangleArea(heights []int) int {
	res := 0

	st := [][]int{}
	heights = append([]int{0}, heights...)
	heights = append(heights, 0)

	ll := len(heights)
	for i := 0; i < ll; i++ {

		for len(st) > 1 && st[len(st)-1][0] > heights[i] {
			last := st[len(st)-1]
			st = st[:len(st)-1]

			left := st[len(st)-1]

			t := last[0] * (i - left[1] - 1)
			res = max(res, t)
		}
		st = append(st, []int{heights[i], i})
	}

	return res
}
