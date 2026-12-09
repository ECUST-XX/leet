package main

func minMutation(startGene string, endGene string, bank []string) int {
	if startGene == endGene {
		return 0
	}

	f := false
	for _, s := range bank {
		if s == endGene {
			f = true
			break
		}
	}
	if !f {
		return -1
	}

	m := map[string]bool{}
	r, res := findDiffOne(m, startGene, endGene, bank, 1)
	if !r {
		return -1
	}

	return res

}

func findDiffOne(m map[string]bool, s, e string, bank []string, num int) (bool, int) {
	m[s] = true
	minres := 100
	for i := 0; i < len(bank); i++ {
		r := checkDiff(s, bank[i])
		if r != 1 {
			continue
		}

		if bank[i] == e {
			delete(m, s)
			return true, num
		}
		if m[bank[i]] {
			continue
		}

		if ok, res := findDiffOne(m, bank[i], e, bank, num+1); ok {
			minres = min(minres, res)
		}
	}

	delete(m, s)
	if minres == 100 {
		return false, 0
	}

	return true, minres
}

func checkDiff(s1, s2 string) int {
	r := 0
	for i := 0; i < len(s1); i++ {
		if s1[i] != s2[i] {
			r++
		}
	}

	return r
}
