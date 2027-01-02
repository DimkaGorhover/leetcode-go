package lc0504

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_convertToBase7(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		num  int
		want string
	}{
		{name: "example_1", num: 100, want: "202"},
		{name: "example_2", num: -7, want: "-10"},
		{name: "zero", num: 0, want: "0"},
		{name: "one", num: 1, want: "1"},
		{name: "minus_one", num: -1, want: "-1"},
		{name: "largest_single_digit", num: 6, want: "6"},
		{name: "base", num: 7, want: "10"},
		{name: "largest_two_digits", num: 48, want: "66"},
		{name: "base_squared", num: 49, want: "100"},
		{name: "negative_multiple_digits", num: -100, want: "-202"},
		{name: "all_digits_in_order", num: 22_875, want: "123456"},
		{name: "max", num: 10_000_000, want: "150666343"},
		{name: "min", num: -10_000_000, want: "-150666343"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, convertToBase7(tt.num))
		})
	}
}
