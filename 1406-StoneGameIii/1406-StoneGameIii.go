// Last updated: 27.12.2026, 23:08:09
func stoneGameIII(stoneValue []int) string {
    // снизу вверх 
    // от n до 0 
    N := len(stoneValue)
    dp := make([]int, N + 1)
    // на каждом этапе игрок хочет максимизирвоать свой score учитывая score предыдущего щага - максимизированный score второго игрока
    //  max ( 
    //  stoneValue[i] - dp[i + 1],
    //  stoneValue[i] + stoneValue[i + 1] - dp[i + 2],
    //  stoneValue[i] + stoneValue[i + 1] + stoneValue[i + 2] - dp[i + 3],
    //)
    var take1, take2, take3 int
    for i := N - 1; i >= 0; i-- {
        take1 = stoneValue[i] - dp[i + 1]
        dp[i] = take1
        if i + 1 < N {
            take2 = stoneValue[i] + stoneValue[i + 1] - dp[i + 2]
            dp[i] = max(dp[i], take2)
        }

        if i + 2 < N {
            take3 = stoneValue[i] + stoneValue[i + 1] + stoneValue[i + 2] - dp[i + 3]
            dp[i] = max(dp[i], take3)
        }
    }   

    if dp[0] > 0 {
        return "Alice"
    }

    if dp[0] < 0 {
        return "Bob"
    }

    return "Tie"
}