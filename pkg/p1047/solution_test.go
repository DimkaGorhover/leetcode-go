package p1047

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_removeDuplicates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    string
		want string
	}{
		{name: "example_1", s: "abbaca", want: "ca"},
		{name: "example_2", s: "azxxzy", want: "ay"},
		{name: "single_char", s: "a", want: "a"},
		{name: "no_duplicates", s: "abc", want: "abc"},
		{name: "non_adjacent_duplicates", s: "aba", want: "aba"},
		{name: "pair", s: "aa", want: ""},
		{name: "odd_run_keeps_one", s: "aaa", want: "a"},
		{name: "even_run_removes_all", s: "aaaa", want: ""},
		{name: "cascade_removes_all", s: "abccba", want: ""},
		{name: "duplicates_at_start", s: "aabc", want: "bc"},
		{name: "duplicates_at_end", s: "abcc", want: "ab"},
		{
			name: "max_size_no_duplicates",
			s:    strings.Repeat("ab", 50_000),
			want: strings.Repeat("ab", 50_000),
		},
		{
			name: "max_size_cascade",
			s:    strings.Repeat("ab", 25_000) + strings.Repeat("ba", 25_000),
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, removeDuplicates(tt.s))
		})
	}
}
