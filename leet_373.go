package main

func kSmallestPairs(nums1 []int, nums2 []int, k int) [][]int {
	hp := [][]int{}

	it := 0
	jt := 0
	t := 0
	for i := 0; i < len(nums1) && i < k; i++ {
		for j := 0; j < len(nums2) && i < k; j++ {
			hp = append(hp, []int{nums1[i], nums2[j], nums1[i] + nums2[j]})
			t++
			if t == k {
				it = i
				jt = j
				break
			}
		}
		if t == k {
			break
		}
	}

	for i := k/2 - 1; i >= 0; i-- {
		siftSmallDown373(hp, i, k)
	}

	f := true
	bf := false
	for i := it; i < len(nums1) && i < k; i++ {
		j := 0
		if f {
			j = jt + 1
			f = false
		}
		for ; j < len(nums2) && i < k; j++ {
			if nums1[i]+nums2[j] > hp[0][2] && j == 0 {
				bf = true
				break
			}
			if nums1[i]+nums2[j] < hp[0][2] {
				hp[0] = []int{nums1[i], nums2[j], nums1[i] + nums2[j]}
				siftSmallDown373(hp, 0, k)
			}
		}
		if bf {
			break
		}
	}

	res := [][]int{}
	for _, v := range hp {
		res = append(res, v[:2])
	}

	return res
}

func siftSmallDown373(arr [][]int, i, n int) {
	for {
		l := 2*i + 1
		r := l + 1
		t := i

		if l >= n {
			return
		}

		if arr[l][2] > arr[t][2] {
			t = l
		}
		if r < n && arr[r][2] > arr[t][2] {
			t = r
		}

		if t == i {
			return
		}

		arr[i], arr[t] = arr[t], arr[i]
		i = t
	}
}
