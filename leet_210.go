package main

type fo210 struct {
	val    int
	pre    map[int]*fo210
	childs []int
}

func findOrder(numCourses int, prerequisites [][]int) []int {
	m := map[int]*fo210{}
	for _, pre := range prerequisites {
		if m[pre[0]] == nil {
			m[pre[0]] = &fo210{val: pre[0], pre: map[int]*fo210{}}
		}
		if m[pre[1]] == nil {
			m[pre[1]] = &fo210{val: pre[1], pre: map[int]*fo210{}}
		}
		m[pre[0]].pre[pre[1]] = m[pre[1]]
	}

	res := []int{}

	for i := 0; i < numCourses; i++ {
		if m[i] == nil {
			res = append(res, i)
			continue
		}

		if len(m[i].childs) != 0 {
			res = append(res, m[i].childs...)
			continue
		}

		r := findO(map[int]int{}, m, i)
		if len(r) == 0 {
			return nil
		}
		res = append(res, r...)
	}

	return uniqArr(res)
}

func findO(mm map[int]int, m map[int]*fo210, s int) []int {
	mm[s] = 1

	res := []int{s}
	if m[s] == nil {
		mm[s] = 2
		return res
	}

	for k := range m[s].pre {
		if mm[k] == 1 {
			return nil
		}
		if mm[k] == 2 {
			res = append(m[k].childs, res...)
			continue
		}

		r := findO(mm, m, k)
		if len(r) == 0 {
			return nil
		}

		m[k].childs = append(m[k].childs, r...)
		res = append(r, res...)
	}

	res = uniqArr(res)
	m[s].childs = res

	mm[s] = 2
	return res
}

func uniqArr(arr []int) []int {
	rr := []int{}
	mm := map[int]bool{}
	for _, v := range arr {
		if mm[v] {
			continue
		}

		mm[v] = true
		rr = append(rr, v)
	}

	return rr
}
