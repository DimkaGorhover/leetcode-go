package lc0506

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_findRelativeRanks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		score []int
		want  []string
	}{
		{
			name:  "example_1",
			score: []int{5, 4, 3, 2, 1},
			want:  []string{"Gold Medal", "Silver Medal", "Bronze Medal", "4", "5"},
		},
		{
			name:  "example_2",
			score: []int{10, 3, 8, 9, 4},
			want:  []string{"Gold Medal", "5", "Bronze Medal", "Silver Medal", "4"},
		},
		{
			name:  "single_athlete_with_min_score",
			score: []int{0},
			want:  []string{"Gold Medal"},
		},
		{
			name:  "two_athletes",
			score: []int{0, 7},
			want:  []string{"Silver Medal", "Gold Medal"},
		},
		{
			name:  "three_athletes",
			score: []int{7, 0, 14},
			want:  []string{"Silver Medal", "Bronze Medal", "Gold Medal"},
		},
		{
			name:  "ascending_scores",
			score: []int{1, 2, 3, 4, 5},
			want:  []string{"5", "4", "Bronze Medal", "Silver Medal", "Gold Medal"},
		},
		{
			name:  "min_and_max_scores",
			score: []int{0, 1_000_000, 500_000, 999_999},
			want:  []string{"4", "Gold Medal", "Bronze Medal", "Silver Medal"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, findRelativeRanks(tt.score))
		})
	}

	t.Run("max_size", func(t *testing.T) {
		t.Parallel()

		const n = 10_000
		score := make([]int, n)
		want := make([]string, n)
		for i := range n {
			score[i] = i
			want[i] = strconv.Itoa(n - i)
		}
		want[n-1], want[n-2], want[n-3] = "Gold Medal", "Silver Medal", "Bronze Medal"

		// not assert.Equal: its diff of 10_000 elements is unreadable
		got := findRelativeRanks(score)
		if len(got) != n {
			t.Fatalf("len = %d, want %d", len(got), n)
		}
		for i := range n {
			if got[i] != want[i] {
				t.Fatalf("rank of score %d = %q, want %q", score[i], got[i], want[i])
			}
		}
	})
}
