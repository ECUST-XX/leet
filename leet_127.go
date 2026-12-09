package main

// todo
func ladderLength127(beginWord string, endWord string, wordList []string) int {
	m := []string{}
	f := false
	mm := map[string]bool{beginWord: true}
	for _, v := range wordList {
		if v == endWord {
			f = true
		}

		if onediff(beginWord, v) {
			if endWord == v {
				return 2
			}
			mm[v] = true
			m = append(m, v)
		}
	}
	if !f {
		return 0
	}

	res := 1

	if ladderBfs(mm, m, wordList, endWord, &res) {
		return res + 1
	}

	return 0
}

func ladderBfs(mm map[string]bool, nextlevel, wordList []string, e string, res *int) bool {
	nt := []string{}
	*res++
	for _, fir := range nextlevel {

		for _, w := range wordList {
			if mm[w] {
				continue
			}
			if onediff(fir, w) {
				if e == w {
					return true
				}
				mm[w] = true
				nt = append(nt, w)
			}
		}
	}

	if len(nt) == 0 {
		return false
	}

	return ladderBfs(mm, nt, wordList, e, res)
}

func onediff(s1, s2 string) bool {
	r := 0
	for i := 0; i < len(s1); i++ {
		if s1[i] != s2[i] {
			r++
			if r > 1 {
				return false
			}
		}
	}

	return true
}
