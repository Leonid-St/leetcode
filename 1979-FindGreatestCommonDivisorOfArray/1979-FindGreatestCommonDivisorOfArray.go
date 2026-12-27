// Last updated: 27.12.2026, 23:06:57
import "math"
func findGCD(nums []int) int {
    min := math.MaxInt
    max := math.MinInt

    for _, n := range nums {
        if n> max {
            max = n
        }
        if n < min {
            min = n
        }
    }

    for max != 0 {
        min , max = max, min % max
    }

    return min 
}