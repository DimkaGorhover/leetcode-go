package lc3408

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTaskManager(t *testing.T) {
	t.Parallel()

	t.Run("example_1", func(t *testing.T) {
		t.Parallel()

		m := Constructor([][]int{{1, 101, 10}, {2, 102, 20}, {3, 103, 15}})
		m.Add(4, 104, 5)
		m.Edit(102, 8)
		assert.Equal(t, 3, m.ExecTop())
		m.Rmv(101)
		m.Add(5, 105, 15)
		assert.Equal(t, 5, m.ExecTop())
	})

	t.Run("empty_returns_minus_one", func(t *testing.T) {
		t.Parallel()

		m := Constructor([][]int{{1, 1, 1}})
		assert.Equal(t, 1, m.ExecTop())
		assert.Equal(t, -1, m.ExecTop())
		m.Add(2, 2, 2)
		m.Rmv(2)
		assert.Equal(t, -1, m.ExecTop())
	})

	t.Run("equal_priority_highest_task_id_first", func(t *testing.T) {
		t.Parallel()

		m := Constructor([][]int{{1, 20, 5}, {2, 30, 5}, {3, 10, 5}})
		assert.Equal(t, 2, m.ExecTop())
		assert.Equal(t, 1, m.ExecTop())
		assert.Equal(t, 3, m.ExecTop())
	})

	t.Run("user_with_many_tasks", func(t *testing.T) {
		t.Parallel()

		m := Constructor([][]int{{1, 1, 30}, {1, 2, 10}, {2, 3, 20}})
		assert.Equal(t, 1, m.ExecTop())
		assert.Equal(t, 2, m.ExecTop())
		assert.Equal(t, 1, m.ExecTop())
	})

	t.Run("zero_ids_and_priority", func(t *testing.T) {
		t.Parallel()

		m := Constructor([][]int{{0, 0, 0}})
		assert.Equal(t, 0, m.ExecTop())
		assert.Equal(t, -1, m.ExecTop())
	})

	t.Run("edit_up_and_down", func(t *testing.T) {
		t.Parallel()

		m := Constructor([][]int{{1, 1, 10}, {2, 2, 20}, {3, 3, 30}})
		m.Edit(1, 40)
		m.Edit(3, 5)
		assert.Equal(t, 1, m.ExecTop())
		assert.Equal(t, 2, m.ExecTop())
		assert.Equal(t, 3, m.ExecTop())
		assert.Equal(t, -1, m.ExecTop())
	})

	t.Run("edit_back_to_old_priority_executes_once", func(t *testing.T) {
		t.Parallel()

		m := Constructor([][]int{{1, 1, 10}, {2, 2, 5}})
		m.Edit(1, 1)
		m.Edit(1, 10)
		assert.Equal(t, 1, m.ExecTop())
		assert.Equal(t, 2, m.ExecTop())
		assert.Equal(t, -1, m.ExecTop())
	})

	t.Run("removed_task_id_reused_by_another_user", func(t *testing.T) {
		t.Parallel()

		m := Constructor([][]int{{1, 1, 10}, {2, 2, 5}})
		m.Rmv(1)
		m.Add(3, 1, 10)
		assert.Equal(t, 3, m.ExecTop())
		assert.Equal(t, 2, m.ExecTop())
		assert.Equal(t, -1, m.ExecTop())
	})

	t.Run("executed_task_id_reused_with_lower_priority", func(t *testing.T) {
		t.Parallel()

		m := Constructor([][]int{{1, 1, 10}, {2, 2, 5}})
		assert.Equal(t, 1, m.ExecTop())
		m.Add(3, 1, 1)
		assert.Equal(t, 2, m.ExecTop())
		assert.Equal(t, 3, m.ExecTop())
		assert.Equal(t, -1, m.ExecTop())
	})

	t.Run("max_size", func(t *testing.T) {
		t.Parallel()

		const n = 100_000
		tasks := make([][]int, n)
		for i := range tasks {
			tasks[i] = []int{i, i, i}
		}
		m := Constructor(tasks)
		// reverse the order: task 0 gets the highest priority
		for i := range n {
			m.Edit(i, 1_000_000_000-i)
		}
		for i := range n {
			if got := m.ExecTop(); got != i {
				t.Fatalf("ExecTop() = %d, want %d", got, i)
			}
		}
	})
}
