package main

// todo
type MedianFinder struct {
	big   []int
	small []int
}

func Constructor295() MedianFinder {
	return MedianFinder{big: []int{}, small: []int{}}
}

func (m *MedianFinder) DelNum(num int) {
	// todo
}

func (m *MedianFinder) AddNum(num int) {
	if len(m.small) == 0 || num >= m.small[0] {
		m.small = append(m.small, num)
		siftBigUp295(m.small, len(m.small)-1)

		if len(m.small)-len(m.big) > 1 {
			t := m.small[0]
			m.small[0], m.small[len(m.small)-1] = m.small[len(m.small)-1], m.small[0]
			siftSmallDown295(m.small, 0, len(m.small)-1)
			m.small = m.small[:len(m.small)-1]

			m.big = append(m.big, t)
			siftSmallUp295(m.big, len(m.big)-1)
		}
	} else {
		m.big = append(m.big, num)
		siftSmallUp295(m.big, len(m.big)-1)

		if len(m.big)-len(m.small) > 0 {
			t := m.big[0]
			m.big[0], m.big[len(m.big)-1] = m.big[len(m.big)-1], m.big[0]
			siftBigDown295(m.big, 0, len(m.big)-1)
			m.big = m.big[:len(m.big)-1]

			m.small = append(m.small, t)
			siftBigUp295(m.small, len(m.small)-1)
		}
	}
}

func (m *MedianFinder) FindMedian() float64 {
	if len(m.big) == len(m.small) {
		return (float64(m.big[0]) + float64(m.small[0])) / 2
	}
	return float64(m.small[0])
}

func siftBigUp295(arr []int, i int) {
	for {
		f := (i - 1) / 2

		if f == i {
			return
		}

		if arr[i] < arr[f] {
			arr[i], arr[f] = arr[f], arr[i]
		}

		i = f
	}
}

func siftSmallUp295(arr []int, i int) {
	for {
		f := (i - 1) / 2

		if f == i {
			return
		}

		if arr[i] > arr[f] {
			arr[i], arr[f] = arr[f], arr[i]
		}

		i = f
	}
}

func siftBigDown295(arr []int, i, n int) {
	for {
		l := i*2 + 1
		r := l + 1
		t := i

		if l >= n {
			return
		}

		if arr[t] < arr[l] {
			t = l
		}
		if r < n && arr[t] < arr[r] {
			t = r
		}

		if t == i {
			return
		}

		arr[t], arr[i] = arr[i], arr[t]
		i = t
	}
}

func siftSmallDown295(arr []int, i, n int) {
	for {
		l := i*2 + 1
		r := l + 1
		t := i

		if l >= n {
			return
		}

		if arr[t] > arr[l] {
			t = l
		}
		if r < n && arr[t] > arr[r] {
			t = r
		}

		if t == i {
			return
		}

		arr[t], arr[i] = arr[i], arr[t]
		i = t
	}
}
