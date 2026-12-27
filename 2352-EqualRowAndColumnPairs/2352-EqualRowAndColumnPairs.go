// Last updated: 27.12.2026, 23:06:28
func equalPairs(grid [][]int) int {
    set := map[string]int{}

    for _, r := range grid {
        set[fmt.Sprint(r)]++
    }

    n := len(grid)
    answer := 0
    //collect column

    for i := 0 ; i < n; i++ {

        column := make([]int, n)

        for j := 0; j < n; j++ {
            column[j] = grid[j][i]
        }

        if count, ok := set[fmt.Sprint(column)]; ok {
            answer += count
        }

    }

    return answer
}