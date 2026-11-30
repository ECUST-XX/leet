package main

func searchMatrix74(matrix [][]int, target int) bool {
	k := rowSearchMatrix(matrix, target)
	if k == -1 {
		return false
	}
	res := arrSearchMatrix(matrix, k, target)
	if res == -1 {
		return false
	}
	return true
}

func rowSearchMatrix(matrix [][]int, target int) int {
	ll := len(matrix)

	s := 0
	e := ll - 1
	for s <= e {
		mid := (s + e) / 2
		if target >= matrix[mid][0] {
			s = mid + 1
		} else {
			e = mid - 1
		}
	}

	if e < 0 {
		return -1
	}

	return e
}

func arrSearchMatrix(matrix [][]int, k, target int) int {
	ll := len(matrix[k])

	s := 0
	e := ll - 1

	for s <= e {
		mid := (s + e) / 2
		if matrix[k][mid] == target {
			return mid
		} else if matrix[k][mid] > target {
			e = mid-1
		} else {
			s = mid+1
		}
	}

	return -1
}
