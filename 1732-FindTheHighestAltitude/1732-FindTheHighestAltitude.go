// Last updated: 27.12.2026, 23:07:22
func largestAltitude(gain []int) int {

    altitude := 0
    max := 0
    for _, g := range gain {
        altitude +=g

        if altitude > max {
            max = altitude
        }
    }

    return max
}