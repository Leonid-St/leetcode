// Last updated: 27.12.2026, 23:12:25
func increasingTriplet(nums []int) bool {
    first, second := math.MaxInt64, math.MaxInt64

    for _,n := range nums {
        if n <= first {
            first = n
        } else if n <= second {
            second = n
        } else {
            return true
        }
    }

    return false
}