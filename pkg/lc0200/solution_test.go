package lc0200

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_numIslands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		grid []string
		want int
	}{
		{
			name: "example_1",
			grid: []string{
				"11110",
				"11010",
				"11000",
				"00000",
			},
			want: 1,
		},
		{
			name: "example_2",
			grid: []string{
				"11000",
				"11000",
				"00100",
				"00011",
			},
			want: 3,
		},
		{name: "single_water", grid: []string{"0"}, want: 0},
		{name: "single_land", grid: []string{"1"}, want: 1},
		{name: "single_row", grid: []string{"10110"}, want: 2},
		{name: "single_column", grid: []string{"1", "0", "1", "1"}, want: 2},
		{name: "diagonal_is_not_connected", grid: []string{"10", "01"}, want: 2},
		{
			// the island is only connected through cells left of and above the previous ones
			name: "spiral",
			grid: []string{
				"11111",
				"00001",
				"11101",
				"10001",
				"11111",
			},
			want: 1,
		},
		{
			name: "island_inside_island",
			grid: []string{
				"11111",
				"10001",
				"10101",
				"10001",
				"11111",
			},
			want: 2,
		},
		{name: "max_size_all_land", grid: repeat(300, strings.Repeat("1", 300)), want: 1},
		{
			name: "max_size_checkerboard",
			grid: repeat(150, strings.Repeat("10", 150), strings.Repeat("01", 150)),
			want: 45_000,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grid := make([][]byte, len(tt.grid))
			for i, row := range tt.grid {
				grid[i] = []byte(row)
			}

			assert.Equal(t, tt.want, numIslands(grid))
		})
	}
}

// repeat returns the given rows repeated n times.
func repeat(n int, rows ...string) []string {
	result := make([]string, 0, n*len(rows))
	for range n {
		result = append(result, rows...)
	}
	return result
}
