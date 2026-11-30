package main

import (
	"fmt"
	"sort"
	"strconv"
)

func combinationSum39(candidates []int, target int) [][]int {
	type obj struct {
		nums []int
		sum  int
	}
	res := []*obj{}
	can := []int{}
	rr := map[string][]int{}

	for _, v := range candidates {
		if v > target {
			continue
		}
		if v == target {
			rr[""] = []int{v}
			continue
		}
		res = append(res, &obj{
			nums: []int{v}, sum: v,
		})
		can = append(can, v)
	}

	f := func(rs []*obj, ns []int) []*obj {
		nrs := []*obj{}
		for _, v := range ns {
			for _, r := range rs {
				nr := &obj{
					nums: append([]int{}, r.nums...),
					sum:  r.sum,
				}
				nr.nums = append(nr.nums, v)
				nr.sum += v
				if nr.sum > target {
					continue
				}
				if nr.sum == target {
					sort.Ints(nr.nums)
					str := fmt.Sprintf("%+v", nr.nums)
					rr[str] = nr.nums
					continue
				}
				nrs = append(nrs, nr)
			}
		}
		return nrs
	}
	rs := res
	for i := 0; i < 40; i++ {
		rs = f(rs, can)
		if len(rs) == 0 {
			break
		}
	}

	rrs := [][]int{}
	for _, s := range rr {
		rrs = append(rrs, s)
	}

	return rrs
}

func xcombinationSum39(candidates []int, target int) [][]int {
	res := [][]int{}
	xcombin(candidates, []int{}, 0, target, &res)

	rr := [][]int{}
	m := map[string]bool{}
	for _, v := range res {
		sort.Ints(v)
		x := ""
		for _, i := range v {
			x += strconv.FormatInt(int64(i), 10)
		}
		if _, ok := m[x]; !ok {
			rr = append(rr, v)
			m[x] = true
		}
	}

	return rr
}

func xcombin(candi, path []int, cur, target int, res *[][]int) {
	if cur == target {
		t := append([]int{}, path...)
		*res = append(*res, t)
		return
	}

	for _, v := range candi {
		cur += v
		if cur > target {
			cur -= v
			continue
		}

		path = append(path, v)
		xcombin(candi, path, cur, target, res)
		path = path[:len(path)-1]
		cur -= v
	}
}
