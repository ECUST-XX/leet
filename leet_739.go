package main

func dailyTemperatures739(temperatures []int) []int {
	st := [][]int{}
	res := make([]int, len(temperatures))

	for i := 0; i < len(temperatures); i++ {
		for len(st) > 0 && st[len(st)-1][0] < temperatures[i] {
			last:=st[len(st)-1]
			st = st[:len(st)-1]
			
			res[last[1]] = i-last[1]
		}
		st = append(st, []int{temperatures[i], i})
	}

	return res
}
