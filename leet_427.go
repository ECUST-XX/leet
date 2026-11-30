package main

type Node427 struct {
	Val         bool
	IsLeaf      bool
	TopLeft     *Node427
	TopRight    *Node427
	BottomLeft  *Node427
	BottomRight *Node427
}

func construct(grid [][]int) *Node427 {
	return findDiffCons(grid, 0, len(grid), 0, len(grid))
}

func findDiffCons(grid [][]int, is, ie, js, je int) *Node427 {
	f := grid[is][js]
	for i := is; i < ie; i++ {
		for j := js; j < je; j++ {
			if f == grid[i][j] {
				continue
			}

			return &Node427{
				Val:         f == 1,
				IsLeaf:      false,
				TopLeft:     findDiffCons(grid, is, (is+ie)/2, js, (js+je)/2),
				TopRight:    findDiffCons(grid, is, (is+ie)/2, (js+je)/2, je),
				BottomLeft:  findDiffCons(grid, (is+ie)/2, ie, js, (js+je)/2),
				BottomRight: findDiffCons(grid, (is+ie)/2, ie, (js+je)/2, je),
			}
		}
	}

	return &Node427{
		Val:    f == 1,
		IsLeaf: true,
	}
}
