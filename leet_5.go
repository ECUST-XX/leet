package main

func longestPalindrome2(s string) string {
	ll := len(s)
	if ll == 1 {
		return s
	}

	start, end := 0, 0
	for i := 0; i < ll; i++ {
		s1, e1 := lp2(s, ll, i, i)
		if end-start < e1-s1 {
			start, end = s1, e1
		}

		if i+1 < ll && s[i] == s[i+1] {
			s2, e2 := lp2(s, ll, i, i+1)
			if end-start < e2-s2 {
				start, end = s2, e2
			}
		}

	}

	return s[start : end+1]
}

func lp2(str string, ll, s, e int) (int, int) {
	for str[s] == str[e] {
		s--
		e++
		if s < 0 {
			break
		}
		if e >= ll {
			break
		}
	}

	s++
	e--

	return s, e
}

// todo
func longestPalindrome5(s string) string {
	if len(s) <= 1 {
		return s
	}

	dp := [][]bool{}
	for i := 0; i < len(s); i++ {
		dp = append(dp, make([]bool, len(s)))
		dp[i][i] = true
	}

	ml := 1
	l := 0
	for i := 1; i < len(s); i++ {
		for j := 0; j < i; j++ {
			if s[i] != s[j] {
				dp[j][i] = false
			} else {
				if i-j == 1 {
					dp[j][i] = true
					if ml < 2 {
						ml = 2
						l = i - 1
					}
				} else {
					if dp[j+1][i-1] == true {
						dp[j][i] = true
						if ml < i-j+1 {
							ml = i - j + 1
							l = j
						}
					}
				}
			}
		}
	}

	return s[l : l+ml]
}
