// Last updated: 27.12.2026, 23:06:46
func countPyramids(grid [][]int) int {
    rows := len(grid)
    columns := len(grid[0])
    dp := make([][]int, rows)

    min3 := func(q,w,e int) int {
        min := q
        if w < q {
            min = w
        }
        if e < min {
            min = e
        }

        return min
    }
    ans := 0
    for i := range dp {
        dp[i] = make([]int, columns)
    }

    for i := rows - 1; i >= 0; i-- {
        for j := columns - 1; j >= 0; j-- {
            if grid[i][j] == 0 {
                dp[i][j] = -1
                continue
            }
            if j == 0 || i == rows - 1 || j == columns -1 {
                dp[i][j] = 0
                continue
            }
            dp[i][j] = min3(dp[i+1][j-1],dp[i+1][j],dp[i+1][j+1]) + 1
            ans += dp[i][j]
        } 
    }


    for i := 0; i < rows; i++ {
        for j := 0; j < columns; j++ {
            if grid[i][j] == 0 {
                dp[i][j] = -1
                continue
            }
            if  i == 0 || j == 0 || j == columns -1 {
                dp[i][j] = 0
                continue
            }
            dp[i][j] =  min3(dp[i-1][j-1],dp[i-1][j],dp[i-1][j+1]) + 1

            ans += dp[i][j]
        } 
    }

    return ans
}