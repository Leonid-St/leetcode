// Last updated: 27.12.2026, 23:15:19
func merge(intervals [][]int) [][]int {
    sort.Slice(intervals,func(i,j int) bool{
        return intervals[i][0] < intervals[j][0]
    })

    result := make([][]int, 0)
    result = append(result, intervals[0])
    pos:=0
    for i := 1; i < len(intervals); i++ {
        prev := result[pos][1]
        nowLeft := intervals[i][0]
        nowRight:= intervals[i][1]
        if prev >= nowLeft && !(prev > nowRight){
            result[pos][1] = intervals[i][1]
        } else if prev > nowRight {
            continue
        } else {
            result = append(result,[]int{nowLeft, nowRight})
            pos++
        }
    }

    return result
}