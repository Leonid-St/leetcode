// Last updated: 27.12.2026, 23:11:12
func findMaxConsecutiveOnes(nums []int) int {
    max, curr := 0, 0
    for _, n := range nums {
        if n == 1 {
            curr++
            if curr > max {
                max = curr
            }
        } else {
            curr = 0
        }
    }
    return max
}