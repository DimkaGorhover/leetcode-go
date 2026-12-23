package lc0419

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_countBattleships(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		board []string
		want  int
	}{
		{
			name: "example_1",
			board: []string{
				"X..X",
				"...X",
				"...X",
			},
			want: 2,
		},
		{name: "example_2", board: []string{"."}, want: 0},
		{name: "single_ship_cell", board: []string{"X"}, want: 1},
		{name: "single_row", board: []string{"XX.X.XXX"}, want: 3},
		{name: "single_column", board: []string{"X", "X", ".", "X"}, want: 2},
		{name: "diagonal_ships_are_separate", board: []string{"X.", ".X"}, want: 2},
		{
			name: "ships_on_all_borders",
			board: []string{
				".XXX.",
				"X...X",
				"X.X.X",
				"X...X",
				".XXX.",
			},
			want: 5,
		},
		{
			name:  "max_size_horizontal_ships",
			board: repeat(100, strings.Repeat("X", 200), strings.Repeat(".", 200)),
			want:  100,
		},
		{
			name:  "max_size_vertical_ships",
			board: repeat(200, strings.Repeat("X.", 100)),
			want:  100,
		},
		{
			name:  "max_size_checkerboard",
			board: repeat(100, strings.Repeat("X.", 100), strings.Repeat(".X", 100)),
			want:  20_000,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := make([][]byte, len(tt.board))
			for i, row := range tt.board {
				board[i] = []byte(row)
			}

			assert.Equal(t, tt.want, countBattleships(board))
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
