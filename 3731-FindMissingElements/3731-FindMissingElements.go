// Last updated: 27.12.2026, 23:05:01
func findMissingElements(nums []int) []int {
    min, max := math.MaxInt, math.MinInt
    a := make([]bool, 101)

    for _, n := range nums {
        a[n] = true
        if n > max {
            max = n
        }
        if n < min {
            min = n
        }
    }

    answer := []int{}
    for i := min; i <= max; i++ {
        if !a[i] {
            answer = append(answer, i)
        }
    }

    return answer
}