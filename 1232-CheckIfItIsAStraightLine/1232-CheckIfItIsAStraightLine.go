// Last updated: 27.12.2026, 23:08:37
func checkStraightLine(coordinates [][]int) bool {
    x1, y1  := coordinates[0][0], coordinates[0][1]
    x2, y2 := coordinates[1][0], coordinates[1][1]
    diffX1, diffY1 := x2-x1, y2-y1
    // angle1 == angle2
    // diffY1 / diffx1 == diffY2 / diffY2
    // in case where diff equals zero 
    // diffX1 * diffY2 == diffX2 * diffY1
    
    var x3, y3, diffX2, diffY2 int
    for i := 2; i < len(coordinates); i++ {
        x3 = coordinates[i][0]  
        y3 = coordinates[i][1]
        diffX2 = x3-x2
        diffY2 = y3-y2
        if !(diffX1 * diffY2 == diffX2 * diffY1) {
            return false
        }
    }

    return true
}