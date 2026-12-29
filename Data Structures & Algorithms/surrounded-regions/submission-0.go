func solve(board [][]byte) {
    rows, cols := len(board), len(board[0])

	var dfs func(r, c int)

	dfs = func(r, c int) {
		if r < 0 || r >= rows || c < 0 || c >= cols || board[r][c] == 'X' || board[r][c] == '#'{
			return
		}

		board[r][c] = '#'

		dfs(r + 1, c)
		dfs(r - 1, c)
		dfs(r, c + 1)
		dfs(r, c - 1)
	}

	for _, r := range []int{0, rows - 1} {
		for c := range cols {
			if board[r][c] == 'O' {
				dfs(r, c)
			}
		}
	}

	for _, c := range []int{0, cols - 1} {
		for r := range rows {
			if board[r][c] == 'O' {
				dfs(r, c)
			}
		}
	}


	for r := range rows {
		for c := range cols {
			if board[r][c] == 'O' {
				board[r][c] = 'X'
			}else if board[r][c] == '#' {
				board[r][c] = 'O'
			}
		}
	}
}
