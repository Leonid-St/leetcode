// Last updated: 27.12.2026, 23:10:35
func findLengthOfLCIS(nums []int) int {
    if len(nums) == 0 {
        return 0
    }
    max := 1
    count := 1
    prev := nums[0]
    
    for i := 1; i < len(nums); i++ {
        if nums[i] > prev {
            count++
        } else {
            if count > max {
                max = count
            }
            count = 1
        }

        prev = nums[i]
    }

    if count > max {
        return count 
    }

    return max 
}