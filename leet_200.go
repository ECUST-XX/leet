package main

func numIslands200(grid [][]byte) int {
	res := 0

	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {
			if grid[i][j] == '0' || grid[i][j] == '2' {
				continue
			}

			if grid[i][j] == '1' {
				res++
				cleanNum(grid, i, j)
			}
		}
	}

	return res
}

func cleanNum(grid [][]byte, i, j int) {
	if i < 0 || j < 0 || i >= len(grid) || j >= len(grid[0]) {
		return
	}
	if grid[i][j] == '0' || grid[i][j] == '2' {
		return
	}
	grid[i][j] = '2'
	cleanNum(grid, i+1, j)
	cleanNum(grid, i-1, j)
	cleanNum(grid, i, j-1)
	cleanNum(grid, i, j+1)
}
