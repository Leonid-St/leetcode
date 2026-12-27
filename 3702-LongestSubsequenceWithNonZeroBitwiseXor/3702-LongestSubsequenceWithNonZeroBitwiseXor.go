// Last updated: 27.12.2026, 23:05:14
func longestSubsequence(nums []int) int {
    if len(nums) == 0 {
        return 0
    }

    xor := 0

    hasNonZero := false

    for i := 0; i  < len(nums); i++ {
        xor ^= nums[i]
        if xor > 0 {
            hasNonZero = true 
        } 
    }

    if xor != 0 {
        return len(nums)
    }

    if !hasNonZero {
        return 0
    }

    return len(nums) - 1


} 