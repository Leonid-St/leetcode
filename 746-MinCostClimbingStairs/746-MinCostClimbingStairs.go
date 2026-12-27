// Last updated: 27.12.2026, 23:10:06
func minCostClimbingStairs(cost []int) int {
    //memo := make([]int, len(cost) + 1 )

   // memo[0] = cost[0]

    //memo[1] = cost[1] 

    // for i := 2; i <= len(cost); i++  {
    //     if i == len(cost)  {
    //         memo[i] = min( memo[i - 1], memo[i - 2] )
    //     }  else {
    //         memo[i] = min( memo[i - 1], memo[i - 2] ) + cost[i]
    //     }

    // }       

    // return memo[len(cost)]

    memo1 := cost[0]
    memo2 := cost[1]
    next := 0
    for i := 2; i <= len(cost); i++ {
        if i == len(cost) {
            next = min(memo1, memo2)
        } else {
            next = min(memo1, memo2) + cost[i]
        }
        memo1 = memo2
        memo2 = next
    }

    return next
}