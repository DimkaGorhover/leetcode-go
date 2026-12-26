package lc0236

import (
	. "github.com/DimkaGorhover/leetcode-go/pkg/common"
)

// lowestCommonAncestor - 236. Lowest Common Ancestor of a Binary Tree
// https://leetcode.com/problems/lowest-common-ancestor-of-a-binary-tree/
func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	f := &lcaFinder{
		p: p,
		q: q,
	}
	f.traverse(root)
	return f.found
}

type lcaFinder struct {
	found, p, q *TreeNode
}

func (f *lcaFinder) traverse(node *TreeNode) bool {
	if f.found != nil || node == nil {
		return false
	}
	current := node.Val == f.p.Val || node.Val == f.q.Val
	left := f.traverse(node.Left)
	right := f.traverse(node.Right)
	if (left && current) || (right && current) || (left && right) {
		f.found = node
		return false
	}
	return current || left || right
}
