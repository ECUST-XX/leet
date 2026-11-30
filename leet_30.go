package main

import "fmt"

func findSubstring(s string, words []string) []int {
	wl := len(words[0])
	if len(s) < wl*len(words) {
		return nil
	}

	ssl := wl * len(words)
	l := 0
	r := ssl - 1

	mm := make(map[string]int)
	oldmm := make(map[string]int)
	for _, w := range words {
		mm[w]++
		oldmm[w]++
	}

	res := []int{}
	for r < len(s) {
		flag := true
		fmt.Println(string(s[l:r+1]),len(s[l:r+1]))
		for i := l; i < r+1; i += wl {
			if mm[s[i:i+wl]] <= 0 {
				flag = false
				break
			}
			mm[s[i:i+wl]]--
		}
		if flag {
			res = append(res, l)
		}

		for k, v := range oldmm {
			mm[k] = v
		}

		l++
		r++
	}

	return res
}
