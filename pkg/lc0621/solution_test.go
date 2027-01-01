package lc0621

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_leastInterval(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		tasks string
		n     int
		want  int
	}{
		{name: "example_1", tasks: "AAABBB", n: 2, want: 8},
		{name: "example_2", tasks: "ACABDB", n: 1, want: 6},
		{name: "example_3", tasks: "AAABBB", n: 3, want: 10},
		{name: "single_task", tasks: "A", n: 100, want: 1},
		{name: "no_cooldown", tasks: "AAABBB", n: 0, want: 6},
		{name: "one_label_idles_between_repeats", tasks: "AAA", n: 2, want: 7},
		{name: "all_distinct_never_idles", tasks: "ABCDEF", n: 100, want: 6},
		{name: "one_dominant_label", tasks: "AAAAAABCDEFG", n: 2, want: 16},
		{name: "more_labels_than_cooldown", tasks: "AAABBBCCCDDD", n: 2, want: 12},
		{name: "idle_slots_exactly_filled", tasks: "AAABBBCC", n: 2, want: 8},
		{name: "unsorted_input", tasks: "BABABA", n: 2, want: 8},
		{
			name:  "max_size_one_label",
			tasks: strings.Repeat("A", 10_000),
			n:     100,
			// 9999 full frames of n+1 intervals, then the last task
			want: 1_009_900,
		},
		{
			name:  "max_size_all_labels",
			tasks: strings.Repeat("ABCDEFGHIJKLMNOPQRSTUVWXYZ", 385)[:10_000],
			n:     25,
			want:  10_000,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, leastInterval([]byte(tt.tasks), tt.n))
		})
	}
}
