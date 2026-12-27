package lc1091

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_shortestPathBinaryMatrix(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		grid [][]int
		want int
	}{
		{name: "example_1", grid: [][]int{{0, 1}, {1, 0}}, want: 2},
		{name: "example_2", grid: [][]int{{0, 0, 0}, {1, 1, 0}, {1, 1, 0}}, want: 4},
		{name: "example_3", grid: [][]int{{1, 0, 0}, {1, 1, 0}, {1, 1, 0}}, want: -1},
		{name: "single_open_cell", grid: [][]int{{0}}, want: 1},
		{name: "single_blocked_cell", grid: [][]int{{1}}, want: -1},
		{name: "end_blocked", grid: [][]int{{0, 0}, {0, 1}}, want: -1},
		{name: "all_open_takes_diagonal", grid: [][]int{{0, 0, 0}, {0, 0, 0}, {0, 0, 0}}, want: 3},
		{name: "center_blocked", grid: [][]int{{0, 0, 0}, {1, 1, 0}, {0, 0, 0}}, want: 4},
		{name: "squeeze_through_diagonal_gap", grid: [][]int{{0, 0, 1}, {0, 1, 0}, {1, 0, 0}}, want: 4},
		{name: "wall_row", grid: [][]int{{0, 0, 0}, {1, 1, 1}, {0, 0, 0}}, want: -1},
		{
			name: "snake",
			grid: [][]int{
				{0, 1, 0, 0, 0},
				{0, 1, 0, 1, 0},
				{0, 1, 0, 1, 0},
				{0, 1, 0, 1, 0},
				{0, 0, 0, 1, 0},
			},
			want: 13,
		},
		{name: "max_size_all_open", grid: square(100, 0), want: 100},
		{name: "max_size_all_blocked", grid: square(100, 1), want: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, shortestPathBinaryMatrix(tt.grid))
		})
	}
}

// square returns an n x n grid filled with v.
func square(n, v int) [][]int {
	grid := make([][]int, n)
	for i := range grid {
		grid[i] = make([]int, n)
		for j := range grid[i] {
			grid[i][j] = v
		}
	}
	return grid
}
