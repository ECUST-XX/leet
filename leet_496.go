package main

func nextGreaterElement(nums1 []int, nums2 []int) []int {
	st := []int{}
	m := map[int]int{}

	for i := 0; i < len(nums2); i++ {
		for len(st) > 0 && st[len(st)-1] < nums2[i] {
			last := st[len(st)-1]
			st = st[:len(st)-1]

			m[last] = nums2[i]
		}

		st = append(st, nums2[i])
	}

	res:=[]int{}
	for _,v:=range nums1{
		if r,ok:= m[v];ok{
			res = append(res,r)
		}else{
			res = append(res, -1)
		}
	}

	return res
}
