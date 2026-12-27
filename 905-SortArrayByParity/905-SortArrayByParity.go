// Last updated: 27.12.2026, 23:09:22
func sortArrayByParity(nums []int) []int {

    last := 0
    i := len(nums) - 1
    for i >= 0 && last < len(nums) && i > last {
        if nums[i] % 2 == 0 {
            nums[last], nums[i] = nums[i],nums[last]
            last++
        } else {
            i--
        }
    }

    return nums
}