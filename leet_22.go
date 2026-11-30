package main

import "strings"

func generateParenthesis22(n int) []string {
	res := []string{}
	generateP(0, 0, n, []string{}, &res)

	return res
}

func generateP(i, j, n int, path []string, res *[]string) {
	if len(path) == n*2 {
		t := strings.Join(path, "")
		*res = append(*res, t)
		return
	}

	for _, v := range []string{"(", ")"} {
		if v == "(" {
			if i == n {
				continue
			}
			i++
		}
		if v == ")" {
			if i <= j || i == 0 {
				continue
			}
			j++
		}

		path = append(path, v)
		generateP(i, j, n, path, res)
		path = path[:len(path)-1]
		if v == "(" {
			i--
		} else {
			j--
		}
	}

}
