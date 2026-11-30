package main

func findWords(board [][]byte, words []string) []string {
	d := dictree{m: make(map[byte]*dictree)}
	for _, v := range words {
		d.add(v)
	}

	res := map[string]bool{}
	for i := 0; i < len(board); i++ {
		for j := 0; j < len(board[0]); j++ {
			searchBoard(board, i, j, &d, "", res)
		}
	}

	r := []string{}
	for v := range res {
		r = append(r, v)
	}

	return r
}

func searchBoard(board [][]byte, i, j int, d *dictree, str string, res map[string]bool) {
	if d == nil {
		return
	}

	if d.end == true {
		res[str] = true
	}

	if i < 0 || j < 0 || i >= len(board) || j >= len(board[0]) || board[i][j] == '0' {
		return
	}

	if d.m[board[i][j]] == nil {
		return
	}

	old := board[i][j]
	str += string(old)
	board[i][j] = '0'
	searchBoard(board, i+1, j, d.m[old], str, res)
	searchBoard(board, i, j+1, d.m[old], str, res)
	searchBoard(board, i-1, j, d.m[old], str, res)
	searchBoard(board, i, j-1, d.m[old], str, res)
	board[i][j] = old
}

type dictree struct {
	m   map[byte]*dictree
	end bool
}

func (d *dictree) add(word string) {
	for i := 0; i < len(word); i++ {
		if d.m[word[i]] == nil {
			d.m[word[i]] = &dictree{
				m: make(map[byte]*dictree),
			}
		}
		d = d.m[word[i]]
	}

	d.end = true
}
