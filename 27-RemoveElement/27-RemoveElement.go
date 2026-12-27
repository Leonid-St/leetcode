// Last updated: 27.12.2026, 23:16:01
func removeElement(nums []int, val int) int {
    last := len(nums) - 1
    founded:=0
    for i:=0; i < len(nums) - founded; i++ {
        if nums[i] == val {
            nums[i], nums[last] = nums[last],  nums[i]
            founded++
            last--
            i--
        }
    }

    return len(nums) - founded
}