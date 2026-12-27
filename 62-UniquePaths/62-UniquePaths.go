// Last updated: 27.12.2026, 23:15:10
func uniquePaths(m int, n int) int {
    memo := make([][]int, m)
    for i:= range memo  {
        arr := make([]int, n)
        arr[0] = 1
        memo[i] = arr
    }

    for i :=range memo[0] {
        memo[0][i] = 1
    }

    for i := 1; i < m; i++ {
        for j:=1; j < n; j++ {
            memo[i][j] = memo[i][j - 1] +  memo[i -1][j]
        }
    }

    return memo[m - 1][n - 1]
}