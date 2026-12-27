func maxAreaOfIsland(grid [][]int) int {
    rows, cols := len(grid), len(grid[0])
	max_area := 0

	var dfs func(r, c int) int
	dfs = func(r, c int) int {
		if r < 0 || r >= rows || c < 0 || c >= cols || grid[r][c] != 1 {
			return 0
		}

		grid[r][c] = 0

		return 1 + dfs(r + 1, c) + dfs(r - 1, c) + dfs(r, c + 1) + dfs(r, c - 1)
	}

	max := func(a, b int) int {
		if a >= b {
			return a
		}
		return b
	}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] != 0 {
				max_area = max(max_area, dfs(r, c))
			}
		}
	}

	return max_area
}
