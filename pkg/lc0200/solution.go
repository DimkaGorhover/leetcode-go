package lc0200

func numIslands(grid [][]byte) int {
	rows := len(grid)
	cols := len(grid[0])
	count := 0
	for row := range rows {
		for col := range cols {
			count += dfs(grid, row, col)
		}
	}
	return count
}

func dfs(grid [][]byte, row int, col int) int {
	rows := len(grid)
	cols := len(grid[0])
	if row < 0 || row >= rows || col < 0 || col >= cols || grid[row][col] == '0' {
		return 0
	}
	grid[row][col] = '0'
	dfs(grid, row-1, col)
	dfs(grid, row+1, col)
	dfs(grid, row, col-1)
	dfs(grid, row, col+1)
	return 1
}
