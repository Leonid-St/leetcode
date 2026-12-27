// Last updated: 27.12.2026, 23:05:52
func subsequencePairCount(nums []int) int {
    mod := 1_000_000_007

    gcd := func(x, y int) int {
        for y != 0 {
            x , y = y, x % y
        }

        return x
    }

    // size := 0

    // for _, n := range nums {
    //     if n > size {
    //         size = n
    //     }
    // }

    // dp := make([][]int, size + 1)

    // for i := range dp {
    //     dp[i] = make([]int, size + 1)
    // }

    // dp[0][0] = 1

    // for _, n := range nums {
    //     nextDP := make([][]int, size + 1)

    //     for i := range  nextDP {
    //         nextDP[i] = make([]int, size + 1 )
    //     }

    //     for j := 0; j <= size; j++ {

    //         divisor1 := gcd(j, n)

    //         for k:= 0; k <= size; k++ {
    //             value := dp[j][k]
    //             if value == 0 {
    //                 continue
    //             }

    //             divisor2 := gcd(k,n)

    //             nextDP[j][k] = (nextDP[j][k]+ value) % mod

    //             nextDP[divisor1][k] = (nextDP[divisor1][k] + value) % mod

    //             nextDP[j][divisor2] = (nextDP[j][divisor2] + value) % mod
    //         }
    //     }
    //     dp = nextDP
    // }

    // ans := 0
	// for j := 1; j <= size; j++ {
	// 	ans = (ans + dp[j][j]) % mod
	// }

	// return ans

    type State struct {
        gcd_1 int 
        gcd_2 int
    }

    DP := map[State]int{}

    DP[ State{gcd_1:0, gcd_2:0} ] = 1

    for _, n := range nums {
        nextDP := map[State]int{}

        for state, count := range DP {
            nextDP[state] = count
        }

        for state, count := range DP {
            // set n -> seq1
            nextState1 := State{
                gcd_1 : gcd(state.gcd_1, n),
                gcd_2 : state.gcd_2,
            }
            nextDP[nextState1] = (nextDP[nextState1] + count) % mod

            // set n -> seq2
            nextState2 := State{
                gcd_1 : state.gcd_1,
                gcd_2 :  gcd(state.gcd_2, n),
            }

            nextDP[nextState2] = (nextDP[nextState2] + count) % mod
        }
        DP = nextDP
        
    }

    answer := 0
    for state, count  := range DP {
        if state.gcd_1 == state.gcd_2 && state.gcd_1 > 0 {
            answer = ( answer + count) % mod 
        }
    }

    return answer
}