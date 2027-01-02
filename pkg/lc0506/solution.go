package lc0506

import (
	"slices"
	"strconv"
)

func findRelativeRanks(score []int) []string {
	pairs := make([]pair, len(score))
	for i := range score {
		pairs[i] = pair{score[i], i}
	}

	slices.SortFunc(pairs, func(a, b pair) int {
		return b.score - a.score
	})

	res := make([]string, len(score))
	for i := range pairs {
		p := pairs[i].pos
		switch i {
		case 0:
			res[p] = "Gold Medal"
		case 1:
			res[p] = "Silver Medal"
		case 2:
			res[p] = "Bronze Medal"
		default:
			res[p] = strconv.Itoa(i + 1)
		}
	}

	return res
}

type pair struct {
	score int
	pos   int
}
