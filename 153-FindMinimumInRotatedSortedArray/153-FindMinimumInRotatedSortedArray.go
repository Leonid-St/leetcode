// Last updated: 27.12.2026, 23:13:50
func findMin(nums []int) int {
    // 5 4 1 2 3
    // 1 2 3 4 5
    // 9 8 7 5 1
    left, right := 0, len(nums) - 1
    var mid int
    for left < right {
        mid = left + ( right - left) / 2
        if nums[mid] <= nums[right] {
            right = mid 
        } else {
            left = mid + 1
        }
    }

    return nums[left]
}