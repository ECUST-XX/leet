package main

import "math"

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func countNodes(root *TreeNode) int {
	return countN(root)
}

func countN(root *TreeNode) int {
	if root == nil {
		return 0
	}

	l := countN(root.Left)
	r := countN(root.Right)

	return l + r + 1
}

func countNodes222(root *TreeNode) int {
	hl := 0
	hr := 0

	l := root
	for l != nil {
		hl++
		l = l.Left
	}
	r := root
	for r != nil {
		hr++
		r = r.Right
	}

	if hl == hr {
		return int(math.Pow(float64(2), float64(hl))) - 1
	}

	return 1 + countNodes222(root.Left) + countNodes222(root.Right)
}
