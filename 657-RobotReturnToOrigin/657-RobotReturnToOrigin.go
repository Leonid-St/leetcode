// Last updated: 27.12.2026, 23:10:42
func judgeCircle(moves string) bool {
    x, y := 0, 0
    //  
    for i := 0; i < len(moves); i++ {

        if moves[i] == 'U' {
            y++
        } else if moves[i] == 'D' {
            y--
        } else if moves[i] == 'R'{
            x++
        } else if moves[i] == 'L' {
            x--
        }
    }

    
    if x == 0 && y == 0 {
        return true
    } 

    return false
}