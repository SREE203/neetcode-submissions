func floodFill(image [][]int, sr int, sc int, color int) [][]int {
    rows, cols := len(image), len(image[0])
	init := image[sr][sc]

	if init == color {
		return image
	}

	var dfs func(r, c int)

	dfs = func(r, c int) {
		if r < 0 || r >= rows || c < 0 || c >= cols || image[r][c] != init {
			return
		}

		image[r][c] = color

		dfs(r + 1, c)
		dfs(r - 1, c)
		dfs(r, c + 1)
		dfs(r, c - 1)
	}

	dfs(sr, sc)

	return image
}