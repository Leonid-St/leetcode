// Last updated: 27.12.2026, 23:06:09
func furthestDistanceFromOrigin(moves string) int {
    sum:=0
    increment :=0
    underscroll:= 0
    for _,v := range moves {
        if v == 'L' {
            increment = -1
            sum += increment
        } else if v== 'R' {
            increment = 1
            sum += increment
        } else {
            underscroll++
        }
    }
    
    if sum > 0 {
        return sum + underscroll
    }

    return (-sum) + underscroll
}