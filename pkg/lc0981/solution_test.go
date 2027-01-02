package lc0981

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTimeMap(t *testing.T) {
	t.Parallel()

	t.Run("example_1", func(t *testing.T) {
		t.Parallel()

		m := Constructor()
		m.Set("foo", "bar", 1)
		assert.Equal(t, "bar", m.Get("foo", 1))
		assert.Equal(t, "bar", m.Get("foo", 3))
		m.Set("foo", "bar2", 4)
		assert.Equal(t, "bar2", m.Get("foo", 4))
		assert.Equal(t, "bar2", m.Get("foo", 5))
	})

	t.Run("empty_store", func(t *testing.T) {
		t.Parallel()

		m := Constructor()
		assert.Empty(t, m.Get("foo", 1))
	})

	t.Run("unknown_key", func(t *testing.T) {
		t.Parallel()

		m := Constructor()
		m.Set("foo", "bar", 1)
		assert.Empty(t, m.Get("bar", 1))
	})

	t.Run("before_between_and_after_timestamps", func(t *testing.T) {
		t.Parallel()

		m := Constructor()
		m.Set("love", "high", 10)
		m.Set("love", "low", 20)
		assert.Empty(t, m.Get("love", 5))
		assert.Equal(t, "high", m.Get("love", 10))
		assert.Equal(t, "high", m.Get("love", 15))
		assert.Equal(t, "low", m.Get("love", 20))
		assert.Equal(t, "low", m.Get("love", 25))
	})

	t.Run("keys_are_independent", func(t *testing.T) {
		t.Parallel()

		m := Constructor()
		m.Set("a", "a1", 1)
		m.Set("b", "b2", 2)
		m.Set("a", "a3", 3)
		m.Set("b", "b4", 4)
		assert.Empty(t, m.Get("b", 1))
		assert.Equal(t, "a1", m.Get("a", 2))
		assert.Equal(t, "b2", m.Get("b", 3))
		assert.Equal(t, "a3", m.Get("a", 4))
		assert.Equal(t, "b4", m.Get("b", 4))
	})

	t.Run("same_value_set_again", func(t *testing.T) {
		t.Parallel()

		m := Constructor()
		m.Set("k", "x", 1)
		m.Set("k", "y", 2)
		m.Set("k", "x", 3)
		assert.Equal(t, "x", m.Get("k", 1))
		assert.Equal(t, "y", m.Get("k", 2))
		assert.Equal(t, "x", m.Get("k", 3))
	})

	t.Run("min_and_max_timestamps", func(t *testing.T) {
		t.Parallel()

		m := Constructor()
		m.Set("k", "first", 1)
		m.Set("k", "last", 10_000_000)
		assert.Equal(t, "first", m.Get("k", 1))
		assert.Equal(t, "first", m.Get("k", 9_999_999))
		assert.Equal(t, "last", m.Get("k", 10_000_000))
	})

	t.Run("max_size", func(t *testing.T) {
		t.Parallel()

		const n = 100_000
		m := Constructor()
		for i := range n {
			m.Set("k", strconv.Itoa(i), 2*i+2)
		}
		// odd timestamps fall between two sets
		for i := range n {
			if got, want := m.Get("k", 2*i+3), strconv.Itoa(i); got != want {
				t.Fatalf("Get(%d) = %q, want %q", 2*i+3, got, want)
			}
		}
	})
}
