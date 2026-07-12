package lc0022

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_generateParenthesis(t *testing.T) {
	t.Parallel()
	t.Run(``, func(t *testing.T) {
		result := generateParenthesis(3)
		assert.Contains(t, result, "((()))")
		assert.Contains(t, result, "(()())")
		assert.Contains(t, result, "(())()")
		assert.Contains(t, result, "()(())")
		assert.Contains(t, result, "()()()")
	})
}
