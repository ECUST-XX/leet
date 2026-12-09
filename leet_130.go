package main

func solve(board [][]byte) {
	l1 := len(board)
	l2 := len(board[0])

	for i := 0; i < l1; i++ {
		for j := 0; j < l2; j++ {
			if i == 0 || j == 0 || i == l1-1 || j == l2-1 {
				if board[i][j] == 'O' {
					changeSolve(&board, i, j, l1, l2)
				}
			}
		}
	}

	for i := 0; i < l1; i++ {
		for j := 0; j < l2; j++ {
			if board[i][j] == 'O' {
				board[i][j] = 'X'
			} else if board[i][j] == 'a' {
				board[i][j] = 'O'
			}
		}
	}

}

func changeSolve(board *[][]byte, i, j, l1, l2 int) {
	if i < 0 || i >= l1 || j < 0 || j >= l2 {
		return
	}
	if (*board)[i][j] != 'O' {
		return
	}
	(*board)[i][j] = 'a'

	changeSolve(board, i+1, j, l1, l2)
	changeSolve(board, i, j+1, l1, l2)
	changeSolve(board, i-1, j, l1, l2)
	changeSolve(board, i, j-1, l1, l2)
}
