package main

func topKFrequent347(nums []int, k int) []int {
	m := map[int][]int{}

	for _, v := range nums {
		if len(m[v]) == 0 {
			m[v] = []int{v, 0}
		}
		m[v][1]++
	}

	arr := [][]int{}
	for _, v := range m {
		arr = append(arr, v)
	}

	hp := arr[:k]
	for i := k/2 - 1; i >= 0; i-- {
		siftBigDown347(hp, i, k)
	}

	for i := k; i < len(arr); i++ {
		if arr[i][1] > hp[0][1] {
			arr[i], hp[0] = hp[0], arr[i]
			siftBigDown347(hp, 0, k)
		}
	}

	res := []int{}
	for _, v := range hp {
		res = append(res, v[0])
	}
	return res
}

func siftBigDown347(arr [][]int, i, n int) {
	for {
		l := 2*i + 1
		r := l + 1
		t := i

		if l >= n {
			return
		}

		if arr[i][1] > arr[l][1] {
			t = l
		}
		if r < n && arr[r][1] < arr[t][1] {
			t = r
		}

		if t == i {
			return
		}

		arr[i], arr[t] = arr[t], arr[i]
		i = t
	}
}

func xtopKFrequent347(nums []int, k int) []int {
	m := map[int]int{}

	maxSum := 0
	for _, v := range nums {
		m[v]++
		maxSum = max(maxSum, m[v])
	}

	arr := make([][]int, maxSum+1)

	for k, v := range m {
		arr[v] = append(arr[v], k)
	}

	res := []int{}
	for i := maxSum; i >= 0; i-- {
		res = append(res, arr[i]...)
	}

	return res[:k]
}
