// Last updated: 27.12.2026, 23:14:55
func climbStairs(n int) int {
    
    // memo := map[int]int{}

    // var recurceFunc func(n int) int

    // recurceFunc = func(n int) int {
    //     if n == 0 || n == 1 {
    //         return 1
    //     }

    //     nMinus1, ok := memo[n - 1]; 
    //     if !ok {
    //         nMinus1 = recurceFunc(n - 1)
    //         memo[n - 1] = nMinus1
    //     }


    //     nMinus2, ok := memo[n - 2]; 
    //     if !ok {
    //         nMinus2 = recurceFunc(n - 2)
    //         memo[n - 2] = nMinus2
    //     }


    //     return nMinus1 + nMinus2
    // }

    // result := recurceFunc(n)

    // return result

    // dp := make([]int,n+1)

    // dp[0] = 1
    // dp[1] = 1
    if n == 0 || n == 1 {
        return 1
    } 
    first , second, third := 1, 1, 0
    for i := 2; i < n +1; i++ {
        third = first + second
        first = second 
        second = third
        // dp[i] = dp[i - 1] + dp[i - 2]

    }

    return  third //dp[n]

}