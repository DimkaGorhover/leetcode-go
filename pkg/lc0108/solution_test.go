package lc0108

import (
	"testing"

	. "github.com/DimkaGorhover/leetcode-go/pkg/common"
	"github.com/stretchr/testify/assert"
)

func Test_sortedArrayToBST(t *testing.T) {
	t.Parallel()

	ascending := make([]int, 10_000)
	for i := range ascending {
		ascending[i] = i - 5_000
	}

	tests := []struct {
		name string
		nums []int
	}{
		{name: "example_1", nums: []int{-10, -3, 0, 5, 9}},
		{name: "example_2", nums: []int{1, 3}},
		{name: "empty", nums: []int{}},
		{name: "single", nums: []int{0}},
		{name: "perfect_tree", nums: []int{1, 2, 3, 4, 5, 6, 7}},
		{name: "even_length", nums: []int{1, 2, 3, 4, 5, 6}},
		{name: "max_length", nums: ascending},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// several trees are valid answers, so check the properties instead of an exact shape
			values, _, balanced := inspect(sortedArrayToBST(tt.nums))
			assert.Equal(t, tt.nums, values, "in-order traversal")
			assert.True(t, balanced, "height-balanced")
		})
	}
}

// inspect returns the in-order values of the tree, its height and whether it is height-balanced.
func inspect(node *TreeNode) (values []int, height int, balanced bool) {
	if node == nil {
		return []int{}, 0, true
	}
	left, leftHeight, leftBalanced := inspect(node.Left)
	right, rightHeight, rightBalanced := inspect(node.Right)

	values = append(append(left, node.Val), right...)
	diff := leftHeight - rightHeight
	return values, 1 + max(leftHeight, rightHeight), leftBalanced && rightBalanced && -1 <= diff && diff <= 1
}
