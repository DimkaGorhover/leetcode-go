package lc0236

import (
	"testing"

	. "github.com/DimkaGorhover/leetcode-go/pkg/common"
)

func find(node *TreeNode, val int) *TreeNode {
	if node == nil || node.Val == val {
		return node
	}
	if found := find(node.Left, val); found != nil {
		return found
	}
	return find(node.Right, val)
}

func Test_lowestCommonAncestor(t *testing.T) {
	t.Parallel()
	example := func() *TreeNode {
		return NewTreeNodeBuilder().AddAll(3, 5, 1, 6, 2, 0, 8).AddNil().AddNil().AddAll(7, 4).Build()
	}
	tests := []struct {
		name string
		root *TreeNode
		p, q int
		want int
	}{
		{name: `example 1`, root: example(), p: 5, q: 1, want: 3},
		{name: `example 2`, root: example(), p: 5, q: 4, want: 5},
		{name: `example 3`, root: NewTreeNodeBuilder().AddAll(1, 2).Build(), p: 1, q: 2, want: 1},
		{name: `deep leaves`, root: example(), p: 7, q: 4, want: 2},
		{name: `across subtrees`, root: example(), p: 6, q: 8, want: 3},
		{name: `right subtree`, root: example(), p: 0, q: 8, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := lowestCommonAncestor(tt.root, find(tt.root, tt.p), find(tt.root, tt.q))
			if want := find(tt.root, tt.want); got != want {
				t.Errorf("lowestCommonAncestor() = %v, want node %d", got, tt.want)
			}
		})
	}
}
