package main

func exist79(board [][]byte, word string) bool {

	for i := 0; i < len(board); i++ {
		for j := 0; j < len(board[0]); j++ {
			if bexist(board, i, j, word, 0) {
				return true
			}
		}
	}

	return false
}

func bexist(board [][]byte, i, j int, word string, k int) bool {
	if i < 0 || j < 0 || i >= len(board) || j >= len(board[0]) || board[i][j] == '0' {
		return false
	}

	if board[i][j] != word[k] {
		return false
	}

	if k == len(word)-1 {
		return true
	}

	old := board[i][j]
	board[i][j] = '0'
	if bexist(board, i+1, j, word, k+1) ||
		bexist(board, i-1, j, word, k+1) ||
		bexist(board, i, j+1, word, k+1) ||
		bexist(board, i, j-1, word, k+1) {
		return true
	}
	board[i][j] = old
	return false
}
