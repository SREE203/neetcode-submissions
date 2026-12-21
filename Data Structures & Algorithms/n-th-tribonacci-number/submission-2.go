func tribonacci(n int) int {
	cache := make([]int, n+1)
	var helper func(n int) int
	helper = func(n int) int{
		if n == 0 {
			return 0
		}else if n == 1 {
			return 1
		}else if n == 2{
			return 1
		}

		if cache[n] != 0 {
			return cache[n]
		}

		cache[n] = helper(n-1) + helper(n-2) + helper(n-3)
		return cache[n]
	}

	return helper(n)
}