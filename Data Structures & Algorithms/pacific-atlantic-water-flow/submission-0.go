func pacificAtlantic(heights [][]int) [][]int {
    rows, cols := len(heights), len(heights[0])

	pacific := make(map[[2]int]struct{})
	atlantic := make(map[[2]int]struct{})
	var dfs func(r, c, prev int, visit map[[2]int]struct{})

	res := make([][]int, 0)

	dfs = func(r, c, prev int, visit map[[2]int]struct{}) {
		_, ok := visit[[2]int{r, c}]
		if r < 0 || r == rows || c < 0 || c == cols || heights[r][c] < prev || ok {
			return
		}

		visit[[2]int{r, c}] = struct{}{}
		dfs(r + 1, c, heights[r][c], visit)
		dfs(r - 1, c, heights[r][c], visit)
		dfs(r, c + 1, heights[r][c], visit)
		dfs(r, c - 1, heights[r][c], visit)
	}

	for c := range cols {
		dfs(0, c,heights[0][c], pacific )
		dfs(rows - 1, c, heights[rows - 1][c], atlantic)
	}

	for r := range rows {
		dfs(r, 0, heights[r][0], pacific)
		dfs(r, cols - 1, heights[r][cols - 1], atlantic)
	}

	for r := range rows {
		for c := range cols {
			coord := []int{r, c}
			_, ok1 := pacific[[2]int{r, c}]
			_, ok2 := atlantic[[2]int{r, c}]

			if ok1 && ok2 {
				res = append(res, coord)
			}
		}
	}

	return res
}
