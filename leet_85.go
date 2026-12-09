package main

func maximalRectangle(matrix [][]byte) int {
	res := 0

	line := make([]int, len(matrix[0]))
	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[0]); j++ {
			if matrix[i][j] == '1' {
				line[j]++
			} else {
				line[j] = 0
			}
		}

		r := largestRectangleArea(line)
		res = max(res, r)
	}

	return res
}
