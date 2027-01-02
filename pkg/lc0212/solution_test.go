package lc0212

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_findWords(t *testing.T) {
	t.Parallel()

	allA := make([]string, 12)
	for i := range allA {
		allA[i] = strings.Repeat("a", 12)
	}

	tests := []struct {
		name  string
		board []string
		words []string
		want  []string
	}{
		{
			name:  "example_1",
			board: []string{"oaan", "etae", "ihkr", "iflv"},
			words: []string{"oath", "pea", "eat", "rain"},
			want:  []string{"eat", "oath"},
		},
		{name: "example_2", board: []string{"ab", "cd"}, words: []string{"abcb"}, want: nil},
		{name: "single_cell", board: []string{"a"}, words: []string{"a", "b", "aa"}, want: []string{"a"}},
		{name: "single_row_both_directions", board: []string{"abc"}, words: []string{"abc", "cba", "ac"}, want: []string{"abc", "cba"}},
		{name: "single_column", board: []string{"a", "b", "c"}, words: []string{"abc", "cb", "ca"}, want: []string{"abc", "cb"}},
		{name: "no_diagonal_moves", board: []string{"ab", "cd"}, words: []string{"ad", "bc", "abdc"}, want: []string{"abdc"}},
		{name: "word_found_twice_is_returned_once", board: []string{"aba"}, words: []string{"ab"}, want: []string{"ab"}},
		{name: "prefix_is_also_a_word", board: []string{"oath"}, words: []string{"oath", "oat", "o"}, want: []string{"oath", "oat", "o"}},
		{name: "shared_prefix_after_sibling_is_found", board: []string{"bac"}, words: []string{"ab", "ac"}, want: []string{"ab", "ac"}},
		{
			name:  "max_size_dead_end_on_last_letter",
			board: allA,
			words: []string{"aaaaaaaaaa", "aaaaaaaaab"},
			want:  []string{"aaaaaaaaaa"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			board := make([][]byte, len(tt.board))
			for i := range board {
				board[i] = []byte(tt.board[i])
			}
			assert.ElementsMatch(t, tt.want, findWords(board, tt.words))
			for i := range board {
				assert.Equal(t, tt.board[i], string(board[i]), "board must be restored")
			}
		})
	}
}
