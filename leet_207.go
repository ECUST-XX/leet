package main

func canFinish207(numCourses int, prerequisites [][]int) bool {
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

	for i := 0; i < numCourses; i++ {
		if m[i] == nil {
			continue
		}

		if len(m[i].childs) != 0 {
			continue
		}

		r := findO207(map[int]int{}, m, i)
		if !r {
			return false
		}

	}

	return true
}

func findO207(mm map[int]int, m map[int]*fo210, s int) bool {
	mm[s] = 1

	if m[s] == nil {
		mm[s] = 2
		return true
	}

	for k := range m[s].pre {
		if mm[k] == 1 {
			return false
		}
		if mm[k] == 2 {
			continue
		}

		r := findO207(mm, m, k)
		if !r {
			return false
		}

	}

	mm[s] = 2
	return true
}
