package main

import "strings"

// todo
func removeKdigits(num string, k int) string {
	if len(num) == k {
		return "0"
	}

	st := []byte{}
	n := 0
	for _, s := range num {
		for n < k && len(st) > 0 && st[len(st)-1] > byte(s) {
			st = st[:len(st)-1]
			n++
		}
		st = append(st, byte(s))
	}

	st = st[:len(st)-k+n]
	res := strings.TrimLeft(string(st), "0")
	if res == "" {
		return "0"
	}
	return res
}
