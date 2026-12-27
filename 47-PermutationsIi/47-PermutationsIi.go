// Last updated: 27.12.2026, 23:15:34
func permuteUnique(nums []int) [][]int {
    answer := [][]int{}

    counts := map[int]int{}
    for _, n := range nums {
        counts[n]++
    }

    var dfs func(cur []int)
    dfs = func(cur []int) {
        if len(cur) == len(nums) {
            tmp := make([]int, len(cur))
            copy(tmp, cur)
            answer = append(answer, tmp)
            return
        }

        for num, count := range counts{
            if count == 0 {
                continue
            }
            cur = append(cur, num)
            counts[num]--
            dfs(cur)
            counts[num]++
            cur = cur[:len(cur) - 1]
        }
    }

    dfs([]int{})

    return answer
}