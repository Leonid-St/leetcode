// Last updated: 27.12.2026, 23:09:32
func stoneGame(piles []int) bool {
    //return true

    N := len(piles)
    // dp[i][j] ->0 1 2 3 4 0
    //              i     j
    dp := make([][]int, N + 2)

    for i := range dp {
        dp[i] = make([]int, N + 2)
    }
    
    // base:= size =1, 1,2,3,4 [1], [2], [3], [4]
    // size = 2 -> [1,2], [2,3], [3,4]
    // size = 3 -> [1,2,3], [2,3,4]

    for size := 1; size <= N; size++ {
        // левая граница
        for i := 0 ; i + size <= N; i++ {
            // правая граница
            j := i + size - 1
            
            Alice := ( (i + j + N) % 2 ) == 1
            if Alice {
                dp[i + 1][j + 1] = max(
                    piles[i] + dp[i + 2][j + 1],
                    piles[j] + dp[i + 1][ j ],
                    )
                continue
            } 

            dp[i + 1][j + 1] = min(
                -piles[i] + dp[i + 2][j + 1],
                -piles[j] + dp[i + 1][ j ],
            )
        }
    }

    return dp[1][N] > 0
}