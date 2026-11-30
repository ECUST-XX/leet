package main

import (
	"bytes"
)

func solveNQueens51(n int) [][]string {
	res := [][]string{}
	path := [][]int{}
	m := [][]byte{}
	for i := 0; i < n; i++ {
		m = append(m, bytes.Repeat([]byte{'.'}, n))
	}

	solveNQ(0, n,0,0, &m, path, &res)

	return res
}

func solveNQ(k, n,i,j int, m *[][]byte, path [][]int, res *[][]string) {
	if k == n {
		t := [][]byte{}
		for range len(*m) {
			t = append(t, bytes.Repeat([]byte{'.'}, n))
		}

		for _, v := range path {
			t[v[0]][v[1]] = 'Q'
		}

		tt := []string{}
		for _, v := range t {
			tt = append(tt, string(v))
		}

		*res = append(*res, tt)
		return
	}

	for ; i < n; i++ {
		for j:=0; j < n; j++ {
			if (*m)[i][j] != '.' {
				continue
			}

			setNQp(m, i, j)
			path = append(path, []int{i, j})
			solveNQ(k+1, n,i,j, m, path, res)
			path = path[:len(path)-1]
			setNQd(m, i, j)
		}
	}
}

func setNQp(m *[][]byte, i, j int) {
	for p := 0; p < len(*m); p++ {
		(*m)[i][p]++
	}

	for p := 0; p < len(*m); p++ {
		(*m)[p][j]++
	}

	for p := 0; p < len(*m); p++ {
		if i+p >= 0 && j+p >= 0 && i+p < len(*m) && j+p < len(*m) {
			(*m)[i+p][j+p]++
		}

		if i-p >= 0 && j-p >= 0 && i-p < len(*m) && j-p < len(*m) {
			(*m)[i-p][j-p]++
		}

		if i+p >= 0 && j-p >= 0 && i+p < len(*m) && j-p < len(*m) {
			(*m)[i+p][j-p]++
		}

		
		if i-p >= 0 && j+p >= 0 && i-p < len(*m) && j+p < len(*m) {
			(*m)[i-p][j+p]++
		}
	}
}
func setNQd(m *[][]byte, i, j int) {
	for p := 0; p < len(*m); p++ {
		(*m)[i][p]--
	}

	for p := 0; p < len(*m); p++ {
		(*m)[p][j]--
	}

	for p := 0; p < len(*m); p++ {
		if i+p >= 0 && j+p >= 0 && i+p < len(*m) && j+p < len(*m) {
			(*m)[i+p][j+p]--
		}

		if i-p >= 0 && j-p >= 0 && i-p < len(*m) && j-p < len(*m) {
			(*m)[i-p][j-p]--
		}

		if i+p >= 0 && j-p >= 0 && i+p < len(*m) && j-p < len(*m) {
			(*m)[i+p][j-p]--
		}

		
		if i-p >= 0 && j+p >= 0 && i-p < len(*m) && j+p < len(*m) {
			(*m)[i-p][j+p]--
		}
	}
}
