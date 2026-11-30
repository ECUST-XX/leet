package main

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
type BSTIterator struct {
	val []int
	k   int
}

func Constructor173(root *TreeNode) BSTIterator {
	r := BSTIterator{val: []int{}}
	getBSTIteratorVal(root, &r.val)

	return r
}

func getBSTIteratorVal(root *TreeNode, res *[]int) {
	if root == nil {
		return
	}
	if root.Left != nil {
		getBSTIteratorVal(root.Left, res)
	}
	*res = append(*res, root.Val)
	if root.Right != nil {
		getBSTIteratorVal(root.Right, res)
	}
}

func (this *BSTIterator) Next() int {
	this.k++
	return this.val[this.k-1]
}

func (this *BSTIterator) HasNext() bool {
	if this.k < len(this.val) {
		return true
	}
	return false
}

/**
 * Your BSTIterator object will be instantiated and called as such:
 * obj := Constructor(root);
 * param_1 := obj.Next();
 * param_2 := obj.HasNext();
 */
