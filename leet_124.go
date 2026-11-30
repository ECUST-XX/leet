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
// TODO
func maxPathSum(root *TreeNode) int {
	res := math.MinInt64

	getMaxPath(root, &res)
	return res
}

func getMaxPath(root *TreeNode, res *int) int {
	if root == nil {
		return 0
	}

	l := max(getMaxPath(root.Left, res), 0)
	r := max(getMaxPath(root.Right, res), 0)
	total := l + r + root.Val

	*res = max(*res, total)

	return root.Val + max(l, r)
}
