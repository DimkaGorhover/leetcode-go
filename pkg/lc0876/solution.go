package lc0876

import (
	. "github.com/DimkaGorhover/leetcode-go/pkg/common"
)

// https://leetcode.com/problems/middle-of-the-linked-list/
func middleNode(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}
	slow := head
	fast := head
	for {
		if fast != nil {
			fast = fast.Next
		}
		if fast == nil {
			break
		}
		fast = fast.Next
		slow = slow.Next
	}
	return slow
}
