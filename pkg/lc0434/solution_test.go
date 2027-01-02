package lc0434

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_countSegments(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    string
		want int
	}{
		{name: "example_1", s: "Hello, my name is John", want: 5},
		{name: "example_2", s: "Hello", want: 1},
		{name: "empty", s: "", want: 0},
		{name: "single_space", s: " ", want: 0},
		{name: "only_spaces", s: "     ", want: 0},
		{name: "single_character", s: "a", want: 1},
		{name: "leading_spaces", s: "   foo bar", want: 2},
		{name: "trailing_spaces", s: "foo bar   ", want: 2},
		{name: "multiple_spaces_between", s: "foo    bar", want: 2},
		{name: "spaces_everywhere", s: "  foo   bar  baz ", want: 3},
		{name: "special_characters", s: "!@#$%^&*() _+-=',.: 42", want: 3},
		{name: "max_size_one_segment", s: strings.Repeat("a", 300), want: 1},
		{name: "max_size_most_segments", s: strings.Repeat("a ", 150), want: 150},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, countSegments(tt.s))
		})
	}
}
