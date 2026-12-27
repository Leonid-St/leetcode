// Last updated: 27.12.2026, 23:05:12
func missingMultiple(nums []int, k int) int {
    arr := make([]bool, 101)

    for _, n := range nums {
        arr[n] = true
    }

    for i, n := range arr {
        if i < k {
            continue
        }
        if !n {
            if i % k == 0 {
                return i
            }
        }
    }

    over100 := 101
    for {  
        if over100 % k == 0 {
            return over100
        }
        over100++
    }

    return 0
}