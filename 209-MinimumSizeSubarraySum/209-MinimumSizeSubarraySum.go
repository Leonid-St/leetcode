// Last updated: 27.12.2026, 23:13:21
func minSubArrayLen(target int, nums []int) int {

    left := 0
    minLength := len(nums) + 1
    n := len(nums)
    sum := 0
    for right := 0; right < n; right++ {
        sum += nums[right]
        for sum >= target {
            if right - left + 1 < minLength{
                minLength = right - left + 1
            }
            sum -=nums[left]
            left++
        }

    }

    if minLength > n {
        return 0
    }

    return minLength
}