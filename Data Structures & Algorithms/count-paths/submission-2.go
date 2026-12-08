func uniquePaths(m int, n int) int {
    
	memo := make(map[[2]int]int)

	var dfs func(row,col int) int 
	dfs = func(row,col int) int{
		if v, ok := memo[[2]int{row, col}]; ok {
    		return v
		}
		if row == m-1 && col == n-1{
			return 1
		}
		if row == m || col == n {
			return 0
		}

		pathCount := dfs(row+1,col) + dfs(row,col+1)
		memo[[2]int{row,col}] = pathCount
		
		return pathCount
	}

	return dfs(0,0)
}
