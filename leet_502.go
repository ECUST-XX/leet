package main

import "sort"

// todo
func findMaximizedCapital(k int, w int, profits []int, capital []int) int {
	arr := [][]int{}
	for i, v := range capital {
		arr = append(arr, []int{v, profits[i]})
	}

	sort.Slice(arr, func(i, j int) bool { return arr[i][0] < arr[j][0] })

	hp := [][]int{}

	cur := 0
	sum := w
	for i := 0; i < k; i++ {
		for cur < len(arr) && arr[cur][0] <= sum {
			hp = append(hp, arr[cur])
			siftBigUp502(hp, len(hp)-1)
			cur++
		}

		ll := len(hp)
		if ll == 0 {
			break
		}

		sum += hp[0][1]
		hp[0], hp[ll-1] = hp[ll-1], hp[0]
		siftSmallDwon502(hp, 0, ll-1)
		hp = hp[:ll-1]
	}

	return sum
}

func siftBigUp502(arr [][]int, i int) {
	for {
		p := (i - 1) / 2

		if p == i {
			return
		}

		if arr[p][1] < arr[i][1] {
			arr[p], arr[i] = arr[i], arr[p]
		} else {
			return
		}

		i = p
	}
}

func siftSmallDwon502(arr [][]int, i, n int) {
	for {
		l := i*2 + 1
		r := l + 1
		t := i

		if l >= n {
			return
		}
		if arr[l][1] > arr[t][1] {
			t = l
		}

		if r < n && arr[r][1] > arr[t][1] {
			t = r
		}

		if t == i {
			return
		}

		arr[t], arr[i] = arr[i], arr[t]
		i = t
	}
}
