func islandsAndTreasure(grid [][]int) {
    rows, cols := len(grid), len(grid[0])

	queue := make([][]int, 0)

	for r := range rows {
		for c := range cols {
			if grid[r][c] == 0 {
				queue = append(queue, []int{r, c})
			}
		}
	}

	var curr []int
	dirs := [][]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	iter := 0

	for len(queue) > 0 {
		l := len(queue)
		iter++
		for _ = range l {
			curr, queue = queue[0], queue[1:]
			for _, dir := range dirs {
				r, c := curr[0] + dir[0], curr[1] + dir[1]
				if r >= 0 && r < rows && c >= 0 && c < cols && grid[r][c] ==  2147483647 {
					grid[r][c] = iter
					queue = append(queue, []int{r, c})
				}
			}
		}
	}
}
