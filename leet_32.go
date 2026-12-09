package main

// todo
func longestValidParentheses(s string) int {
	st := []int{}
	res := 0

	st = append(st, -1)
	for i := 0; i < len(s); i++ {
		if s[i] == '(' {
			st = append(st, i)
		} else {
			st = st[:len(st)-1]
			if len(st) == 0 {
				st = append(st, i)
			} else {
				res = max(res, i-st[len(st)-1])
			}
		}
	}

	return res
}
