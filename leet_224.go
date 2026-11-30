package main

import "strconv"

func calculate(s string) int {
	ans:=0
	stack := []int{1}
	flag := 1
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ':
		case '+':
			flag = stack[len(stack)-1]

		case '-':
			flag = -stack[len(stack)-1]
		case '(':
			stack = append(stack, flag)
		case ')':
			stack = stack[:len(stack)-1]
		}

		if s[i] >= '0' && s[i] <= '9' {
			numStr := []byte{}
			for ; i < len(s); i++ {
				if s[i] >= '0' && s[i] <= '9' {
					numStr = append(numStr, s[i])
				} else {
					i--
					break
				}
			}
			n, err := strconv.ParseInt(string(numStr), 10, 64)
			if err != nil {
				return 0
			}

			ans+=flag*int(n)
		}

	}

	return ans
}
