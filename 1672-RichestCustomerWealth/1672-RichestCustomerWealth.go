// Last updated: 27.12.2026, 23:07:27
func maximumWealth(accounts [][]int) int {
    max := 0
    for _, a := range accounts {
        localMax := 0
        for _, w := range a {
            localMax += w
        }
        if localMax > max {
            max = localMax
        }
    }

    return max
}