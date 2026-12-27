package lc1091

// https://leetcode.com/problems/shortest-path-in-binary-matrix/
func shortestPathBinaryMatrix(grid [][]int) int {
	rows := len(grid)
	cols := len(grid[0])

	firstNode := item{0, 0, 1}
	lastNode := item{rows - 1, cols - 1, 1}

	visited := [101][101]bool{}

	mustSkip := func(node item) bool {
		rows := len(grid)
		cols := len(grid[0])
		return node.row < 0 || node.row >= rows ||
			node.col < 0 || node.col >= cols ||
			grid[node.row][node.col] == 1 || visited[node.row][node.col]
	}

	if mustSkip(firstNode) || mustSkip(lastNode) {
		return -1
	}

	deque := []item{firstNode}
	dequeIdx := 0

	visited[0][0] = true

	for dequeIdx < len(deque) {
		i := deque[dequeIdx]
		dequeIdx++
		if i.col == cols-1 && i.row == rows-1 {
			return i.dist
		}
		nextDist := i.dist + 1
		fromRow, toRow := max(0, i.row-1), min(i.row+1, rows-1)
		fromCol, toCol := max(0, i.col-1), min(i.col+1, cols-1)
		for row := fromRow; row <= toRow; row++ {
			for col := fromCol; col <= toCol; col++ {
				nextNode := item{row, col, nextDist}
				if mustSkip(nextNode) {
					continue
				}
				visited[row][col] = true
				deque = append(deque, nextNode)
			}
		}
	}

	return -1
}

type item struct {
	row, col, dist int
}
