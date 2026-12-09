package main

import "math"

// todo
func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	if len(nums1) > len(nums2) {
		nums1, nums2 = nums2, nums1
	}

	m := len(nums1)
	n := len(nums2)
	mid := (m + n + 1) / 2

	i := 0
	j := m
	for i <= j {
		n1 := (i + j) / 2
		n2 := mid - n1

		n1MidL, n1MidR := math.MinInt, math.MaxInt
		n2MidL, n2MidR := math.MinInt, math.MaxInt
		if n1 > 0 {
			n1MidL = nums1[n1-1]
		}
		if n1 < m {
			n1MidR = nums1[n1]
		}

		if n2 > 0 {
			n2MidL = nums2[n2-1]
		}
		if n2 < n {
			n2MidR = nums2[n2]
		}

		if n1MidL <= n2MidR && n1MidR >= n2MidL {
			if (m+n)%2 == 1 {
				return float64(max(n1MidL, n2MidL))
			}
			return (float64(max(n1MidL, n2MidL)) + float64(min(n1MidR, n2MidR))) / 2
		} else if n1MidL > n2MidR {
			j = n1 - 1
		} else {
			i = n1 + 1
		}
	}

	return 0
}
