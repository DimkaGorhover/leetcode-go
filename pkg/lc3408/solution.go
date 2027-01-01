package lc3408

import (
	"container/heap"
)

// TaskManager is a task management system that allows users to manage their tasks,
// each associated with a priority. The system should efficiently handle adding,
// modifying, executing, and removing tasks.
// LeetCode task link: https://leetcode.com/problems/design-task-manager/
type TaskManager struct {
	hc    *heapContainer
	table map[int]*task
}

// Constructor initializes the task manager with a list of user-task-priority triples.
// Each element in the input list is of the form [userId, taskID, priority],
// which adds a task to the specified user with the given priority.
func Constructor(tasks [][]int) TaskManager {
	tm := TaskManager{
		hc: &heapContainer{
			data:   make([]*task, len(tasks)),
			length: len(tasks),
		},
		table: make(map[int]*task, len(tasks)),
	}

	// single allocation of all task structs
	block := make([]task, len(tasks))

	for i, entry := range tasks {
		block[i].id = entry[1]
		block[i].userID = entry[0]
		block[i].priority = entry[2]
		block[i].heapPos = i
		t := &block[i]
		tm.hc.data[i] = t
		tm.table[t.id] = t
	}

	heap.Init(tm.hc)

	return tm
}

// Add adds a task with the specified taskID and priority to the user with userId.
// It is guaranteed that taskID does not exist in the system.
func (m *TaskManager) Add(userID int, taskID int, priority int) {
	t := &task{
		id:       taskID,
		userID:   userID,
		priority: priority,
		heapPos:  m.hc.length,
	}
	heap.Push(m.hc, t)
	m.table[t.id] = t
}

// Edit updates the priority of the existing taskID to newPriority.
// It is guaranteed that taskID exists in the system.
func (m *TaskManager) Edit(taskID int, newPriority int) {
	t := m.table[taskID]
	t.priority = newPriority
	heap.Fix(m.hc, t.heapPos)
}

// Rmv removes the task identified by taskID from the system.
// It is guaranteed that taskID exists in the system
func (m *TaskManager) Rmv(taskID int) {
	t := m.table[taskID]
	heap.Remove(m.hc, t.heapPos)
	delete(m.table, t.id)
}

// ExecTop executes the task with the highest priority across all users.
// If there are multiple tasks with the same highest priority,
// execute the one with the highest taskID. After executing,
// the taskID is removed from the system. Return the userId associated
// with the executed task. If no tasks are available, return -1.
func (m *TaskManager) ExecTop() int {
	if m.hc.Len() == 0 {
		return -1
	}
	t := heap.Pop(m.hc).(*task) //nolint:errcheck // heap only holds *task
	delete(m.table, t.id)
	return t.userID
}

type task struct {
	id       int
	userID   int
	priority int
	heapPos  int
}

type heapContainer struct {
	data   []*task
	length int
}

func (h *heapContainer) Len() int {
	return h.length
}

func (h *heapContainer) Less(i, j int) bool {
	left := h.data[i]
	right := h.data[j]
	if left.priority != right.priority {
		return left.priority > right.priority
	}
	return left.id > right.id
}

func (h *heapContainer) Swap(i, j int) {
	left := h.data[i]
	right := h.data[j]

	left.heapPos = j
	right.heapPos = i

	h.data[i] = right
	h.data[j] = left
}

func (h *heapContainer) Push(value any) {
	t := value.(*task) //nolint:errcheck // heap only holds *task
	if h.length < len(h.data) {
		h.data[h.length] = t
	} else {
		h.data = append(h.data, t)
	}
	h.length++
}

func (h *heapContainer) Pop() any {
	// This approach prevents Go running gc because returned element stays in the slice.
	// However, this is ok for leetcode.
	h.length--
	return h.data[h.length]
}
