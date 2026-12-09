package main

type ce399 struct {
	val     string
	weight  []float64
	friends []string
}

func calcEquation(equations [][]string, values []float64, queries [][]string) []float64 {
	m := map[string]*ce399{}

	for k, v := range equations {
		if m[v[0]] == nil {
			m[v[0]] = &ce399{
				val: v[0],
			}
		}
		if m[v[1]] == nil {
			m[v[1]] = &ce399{
				val: v[1],
			}
		}

		m[v[0]].friends = append(m[v[0]].friends, v[1])
		m[v[0]].weight = append(m[v[0]].weight, values[k])

		m[v[1]].friends = append(m[v[1]].friends, v[0])
		m[v[1]].weight = append(m[v[1]].weight, 1/values[k])
	}

	res := []float64{}
	for _, v := range queries {
		_, ok1 := m[v[0]]
		_, ok2 := m[v[1]]
		if !ok1 && !ok2 {
			res = append(res, -1)
			continue
		}

		if v[0] == v[1] {
			res = append(res, 1)
			continue
		}

		t := calcE(map[string]bool{}, m, v[0], v[1], equations, values)
		res = append(res, t)
	}

	return res
}

func calcE(mm map[string]bool, m map[string]*ce399, s, e string, equations [][]string, values []float64) float64 {
	mm[s] = true
	if m[s] == nil {
		return -1
	}
	for k, v := range m[s].friends {
		if v == e {
			return m[s].weight[k]
		}

		if mm[v] {
			continue
		}

		t := calcE(mm, m, v, e, equations, values)
		if t != -1 {
			return t * m[s].weight[k]
		}
	}

	return -1
}
