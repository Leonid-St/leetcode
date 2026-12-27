// Last updated: 27.12.2026, 23:08:49
func removeCoveredIntervals(intervals [][]int) int {
    slices.SortFunc(intervals, func(a, b []int) int {
        if a[0] == b[0] {
            return b[1] - a[1]
        }

        return a[0] - b[0]
    })

    fmt.Println(intervals)

    result := 0
    prev := 0
    
    for i := 0; i < len(intervals); i++ {
        if intervals[i][1] > prev {
            result++
            prev = intervals[i][1]
        } 
        
    }

    return result
}