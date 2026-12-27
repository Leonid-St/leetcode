// Last updated: 27.12.2026, 23:15:37
func permute(nums []int) [][]int {
    answer := [][]int{}
    var dfs func(cur []int) 
    dfs = func(cur []int) {
        if len(cur) == len(nums){
            copied := make([]int, len(cur))
            copy(copied, cur)
            answer = append(answer, copied)
            return
        }


        for _, n := range  nums {
            found := false
            for _, c := range cur {
                if c == n {
                    found = true
                    break
                }
            }

            if !found {
                cur = append(cur,  n)
                dfs(cur)
                cur = cur[:len(cur) - 1]
            }
        }

    }

    dfs([]int{})

    return  answer
}