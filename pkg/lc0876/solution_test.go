package lc0876

import (
	"testing"

	"github.com/stretchr/testify/assert"

	. "github.com/DimkaGorhover/leetcode-go/pkg/common"
)

func Test_middleNode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		head *ListNode
		want *ListNode
	}{
		{name: "odd length", head: ListNodeOf(1, 2, 3, 4, 5), want: ListNodeOf(3, 4, 5)},
		{name: "even length, second middle", head: ListNodeOf(1, 2, 3, 4, 5, 6), want: ListNodeOf(4, 5, 6)},
		{name: "single node", head: ListNodeOf(1), want: ListNodeOf(1)},
		{name: "two nodes", head: ListNodeOf(1, 2), want: ListNodeOf(2)},
		{name: "three nodes", head: ListNodeOf(7, 8, 9), want: ListNodeOf(8, 9)},
		{name: "duplicates", head: ListNodeOf(5, 5, 5, 5), want: ListNodeOf(5, 5)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, middleNode(tt.head))
		})
	}
}
