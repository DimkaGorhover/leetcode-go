package lc0130

func solve(board [][]byte) {
	rows := len(board)
	cols := len(board[0])

	for row := range rows {
		connect(board, row, 0)
		connect(board, row, cols-1)
	}

	for col := range cols {
		connect(board, 0, col)
		connect(board, rows-1, col)
	}

	for row := range rows {
		for col := range cols {
			if board[row][col] == 'O' {
				board[row][col] = 'X'
			}
			if board[row][col] == '#' {
				board[row][col] = 'O'
			}
		}
	}
}

func connect(board [][]byte, row int, col int) {
	rows := len(board)
	cols := len(board[0])

	if row < 0 || row >= rows || col < 0 || col >= cols || board[row][col] != 'O' {
		return
	}

	board[row][col] = '#'

	connect(board, row-1, col)
	connect(board, row+1, col)

	connect(board, row, col-1)
	connect(board, row, col+1)
}
