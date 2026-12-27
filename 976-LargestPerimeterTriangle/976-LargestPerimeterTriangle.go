// Last updated: 27.12.2026, 23:09:10
func largestPerimeter(nums []int) int {
   slices.SortFunc(nums, func(a, b int) int  { return b - a })
   //slices.Sort(nums)
    for i := 0; i  < len(nums) -2;  i++ {
        if nums[i] < nums[i + 1] + nums[i + 2] {
            return nums[i] + nums[i + 1] + nums[i + 2]
        }
    }

    return 0
}