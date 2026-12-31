func orangesRotting(grid [][]int) int {
    rows, cols := len(grid), len(grid[0])
	queue := make([][]int, 0)
	minutes := -1
	o, ro := 0, 0
	for r := range rows {
		for c := range cols {
			if grid[r][c] == 1 {
				o++
			}
			if grid[r][c] == 2 {
				queue = append(queue, []int{r, c})
				ro++
			}
		}
	}

	if ro == 0 && o > 0{
		return -1
	}else if ro == 0{
		return 0
	}

	dirs := [][]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for len(queue) > 0 {
		l := len(queue)
		var curr []int

		for _ = range l {
			curr, queue = queue[0], queue[1:]
			for _, dir := range dirs {
				r, c := curr[0] + dir[0], curr[1] + dir[1]
				if r >= 0 && r < rows && c >= 0 && c < cols && grid[r][c] == 1{
					queue = append(queue, []int{r, c})
					grid[r][c] = 2
					o--
				}
			}
		}

		minutes++
	}

	if o > 0 {
		return -1
	}
	return minutes
}