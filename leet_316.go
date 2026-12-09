package main

// todo
func removeDuplicateLetters(s string) string {
	m := map[byte]int{}
	for _, v := range s {
		m[byte(v)]++
	}

	st := []byte{}
	mm := map[byte]bool{}
	for i := 0; i < len(s); i++ {
		m[s[i]]--
		if mm[s[i]] {
			continue
		}

		for len(st) > 0 && st[len(st)-1] > s[i] && m[st[len(st)-1]] > 0 {
			last := st[len(st)-1]
			st = st[:len(st)-1]

			mm[last] = false
		}

		mm[s[i]] = true
		st = append(st, s[i])
	}

	return string(st)
}
