package lc0621

// https://leetcode.com/problems/task-scheduler/
func leastInterval(tasks []byte, n int) int {
	if len(tasks) <= 1 {
		return len(tasks)
	}

	counter := ['Z' - 'A' + 1]int{}
	maxTask := 0
	topFreqTasks := 0
	for i := range tasks {
		task := tasks[i] - 'A'
		counter[task]++
		if maxTask == counter[task] {
			// there are 2 or more tasks appeared
			topFreqTasks++
		}
		if maxTask < counter[task] {
			maxTask = counter[task]
			topFreqTasks = 1
		}
	}

	partCount := maxTask - 1
	partLength := n - (topFreqTasks - 1)
	emptySlots := partCount * partLength
	availTasks := len(tasks) - maxTask*topFreqTasks
	idles := max(0, emptySlots-availTasks)

	return len(tasks) + idles
}
