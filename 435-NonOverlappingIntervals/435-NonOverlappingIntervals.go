// Last updated: 27.12.2026, 23:11:38
func eraseOverlapIntervals(intervals [][]int) int {
    slices.SortFunc(intervals, func(a, b []int) int{
        return  a[1] -  b[1]
    })

    end := math.MinInt
    answer := 0

    for i := 0; i < len(intervals); i++ {
        curStart, curEnd := intervals[i][0], intervals[i][1]

        if curStart >= end {
            end = curEnd
        } else {
            answer++
        }
    }

    return answer

}