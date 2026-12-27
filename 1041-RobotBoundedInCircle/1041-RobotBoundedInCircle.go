// Last updated: 27.12.2026, 23:08:56
func isRobotBounded(instructions string) bool {
    x, y:= 0, 0
    // 0 = up, 1 = righ, 2 = down , 3 = left
    dirs := [][]int{[]int{0,1}, []int{1,0}, []int{0,-1}, []int{-1,0}}

    // up
    idx := 0

    for _, i := range []rune(instructions) {
        if i == 'L' {
            idx = (idx  + 3) % 4
        } else if i == 'R' {
            idx = (idx + 1) % 4
        } else {
            x += dirs[idx][0]
            y += dirs[idx][1]
        }   
    }

    return x == 0 && y == 0 || idx != 0 
}