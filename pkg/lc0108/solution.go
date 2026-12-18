package lc0108

import (
	. "github.com/DimkaGorhover/leetcode-go/pkg/common"
)

//goland:noinspection SpellCheckingInspection
func sortedArrayToBST(nums []int) *TreeNode {
	return build(nums, 0, len(nums))
}

//goland:noinspection SpellCheckingInspection
func build(nums []int, left int, right int) *TreeNode {
	if left >= right {
		return nil
	}
	mid := left + ((right - left) >> 1)
	return &TreeNode{
		Val:   nums[mid],
		Left:  build(nums, left, mid),
		Right: build(nums, mid+1, right),
	}
}
