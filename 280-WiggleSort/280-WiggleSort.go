// Last updated: 27.12.2026, 23:12:53
func wiggleSort(nums []int)  {
    // even i := nums[i] >= nums[i + 1]
    //  odd i := nums[i] <= nums[i + 1]
    for i := 0; i < len(nums) - 1; i++  {
        if i % 2 == 0 && nums[i] > nums[i + 1]{
            nums[i], nums[i + 1] = nums[i + 1], nums[i]
        } else if i % 2 == 1 && nums[i] < nums[i + 1] {
            nums[i], nums[i + 1] = nums[i + 1], nums[i]
        }
    }
}