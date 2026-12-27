// Last updated: 27.12.2026, 23:09:25
func isMonotonic(nums []int) bool {
    prev := nums[0]
    //[1,2,3,3,4,4,5]
    MonotonicIncrease := true
    for i := 1; i < len (nums); i++ {
        if nums[i] < prev {
            MonotonicIncrease = false
            break
        }
        prev = nums[i]
    }
    if MonotonicIncrease {
        return MonotonicIncrease
    }

    // [5,5,4,3,2,2,1] 
    prev = nums[0]
    MonotonicDecrease := true
    for i := 1; i < len (nums); i++ {
        if nums[i] > prev {
            MonotonicDecrease = false
            break
        }
        prev = nums[i]
    }

    return MonotonicDecrease
}