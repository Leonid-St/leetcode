// Last updated: 27.12.2026, 23:13:36
func majorityElement(nums []int) int {
    slices.Sort(nums)
    return nums[(len(nums) -1) / 2]
}