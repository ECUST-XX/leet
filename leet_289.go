package main

func gameOfLife(board [][]int) {
	l1 := len(board)
	l2 := len(board[0])

	for i := 0; i < l1; i++ {
		for j := 0; j < l2; j++ {
			l := 0
			if i-1 >= 0 && j-1 >= 0 && i-1 < l1 && j-1 < l2 && (board[i-1][j-1] == 1 || board[i-1][j-1] == -10) {
				l++
			}
			if i-1 >= 0 && j >= 0 && i-1 < l1 && j < l2 && (board[i-1][j] == 1 || board[i-1][j] == -10) {
				l++
			}
			if i-1 >= 0 && j+1 >= 0 && i-1 < l1 && j+1 < l2 && (board[i-1][j+1] == 1 || board[i-1][j+1] == -10) {
				l++
			}
			if i >= 0 && j-1 >= 0 && i < l1 && j-1 < l2 && (board[i][j-1] == 1 || board[i][j-1] == -10) {
				l++
			}
			if i >= 0 && j+1 >= 0 && i < l1 && j+1 < l2 && (board[i][j+1] == 1 || board[i][j+1] == -10) {
				l++
			}
			if i+1 >= 0 && j-1 >= 0 && i+1 < l1 && j-1 < l2 && (board[i+1][j-1] == 1 || board[i+1][j-1] == -10) {
				l++
			}
			if i+1 >= 0 && j >= 0 && i+1 < l1 && j < l2 && (board[i+1][j] == 1 || board[i+1][j] == -10) {
				l++
			}
			if i+1 >= 0 && j+1 >= 0 && i+1 < l1 && j+1 < l2 && (board[i+1][j+1] == 1 || board[i+1][j+1] == -10) {
				l++
			}

			if board[i][j] == 1 {
				if l < 2 || l > 3 {
					board[i][j] = -10
				}
			} else {
				if l == 3 {
					board[i][j] = 10
				}
			}
		}
	}

	for i := 0; i < l1; i++ {
		for j := 0; j < l2; j++ {
			if board[i][j] == 10 {
				board[i][j] = 1
			} else if board[i][j] == -10 {
				board[i][j] = 0
			}
		}
	}
}
