package lc0419

func countBattleships(board [][]byte) int {
	rows := len(board)
	if rows == 0 {
		return 0
	}

	cols := len(board[0])
	count := 0

	for row := range rows {
		for col := 0; col < cols; col++ {
			// continue if empty space
			if board[row][col] == '.' {
				continue
			}

			// if not first row -> skip counting ship vertically because counted horizontally already
			if row > 0 && board[row-1][col] == board[row][col] {
				continue
			}

			// ship is found
			count++

			// skip horizontal ship
			for col < cols && board[row][col] == 'X' {
				col++
			}
		}
	}

	// time complexity: O(1)
	// time complexity: O(n*m)

	return count
}
