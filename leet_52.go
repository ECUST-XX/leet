package main

import (
	"bytes"
)

func totalNQueens(n int) int {
	res := [][]string{}
	path := [][]int{}
	m := [][]byte{}
	for i := 0; i < n; i++ {
		m = append(m, bytes.Repeat([]byte{'.'}, n))
	}

	solveNQ(0, n, 0, 0, &m, path, &res)

	return len(res)
}
 