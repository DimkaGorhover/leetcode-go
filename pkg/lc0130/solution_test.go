package lc0130

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_solve(t *testing.T) {
	t.Parallel()

	// rows are strings, so a failed assert prints a readable diff instead of byte codes
	tests := []struct {
		name  string
		board []string
		want  []string
	}{
		{
			name: "test_001",
			board: []string{
				"XXXX",
				"XOOX",
				"XXOX",
				"XOXX",
			},
			want: []string{
				"XXXX",
				"XXXX",
				"XXXX",
				"XOXX",
			},
		},
		{
			name:  "test_002",
			board: []string{"X"},
			want:  []string{"X"},
		},
		{
			name:  "test_003",
			board: []string{"OO", "OO"},
			want:  []string{"OO", "OO"},
		},
		{
			name: "test_004",
			board: []string{
				"XOXOXOOOXO",
				"XOOXXXOOOX",
				"OOOOOOOOXX",
				"OOOOOOXOOX",
				"OOXXOXXOOO",
				"XOOXXXOXXO",
				"XOXOOXXOXO",
				"XXOXXOXOOX",
				"OOOOXOXOXO",
				"XXOXXXXOOO",
			},
			want: []string{
				"XOXOXOOOXO",
				"XOOXXXOOOX",
				"OOOOOOOOXX",
				"OOOOOOXOOX",
				"OOXXOXXOOO",
				"XOOXXXXXXO",
				"XOXXXXXOXO",
				"XXOXXXXOOX",
				"OOOOXXXOXO",
				"XXOXXXXOOO",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := make([][]byte, len(tt.board))
			for i, row := range tt.board {
				board[i] = []byte(row)
			}

			solve(board)

			actual := make([]string, len(board))
			for i, row := range board {
				actual[i] = string(row)
			}
			assert.Equal(t, tt.want, actual)
		})
	}
}
