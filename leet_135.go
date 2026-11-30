package main

func candy(ratings []int) int {
	ll := len(ratings)
	if ll == 1 {
		return 1
	}

	r := make([]int, ll)
	if ratings[0] < ratings[1] {
		r[0] = 1
		r[1] = 2
	} else {
		r[0] = 1
		r[1] = 1
	}

	for i := 1; i < ll-1; i++ {
		if ratings[i] < ratings[i+1] {
			r[i+1] = r[i] + 1
		} else {
			r[i+1] = 1
		}
	}

	l := make([]int, ll)
	if ratings[ll-1] < ratings[ll-2] {
		l[ll-1] = 1
		l[ll-2] = 2
	} else {
		l[ll-1] = 1
		l[ll-2] = 1
	}

	for i := ll - 2; i >= 1; i-- {
		if ratings[i] < ratings[i-1] {
			l[i-1] = l[i] + 1
		} else {
			l[i-1] = 1
		}
	}

	sum := 0
	for i := 0; i < ll; i++ {
		sum += max(r[i],l[i])
	}

	return sum
}
