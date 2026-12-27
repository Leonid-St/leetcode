// Last updated: 27.12.2026, 23:16:03
func removeDuplicates(nums []int) int {
    res:=0
    for i:=1; i < len(nums); i++ {
        if nums[res] != nums[i] {
            res ++
            // [1,1,2,2,3,3]
            // [1,2,3]
            nums[res]=nums[i]
        }
    }

    return res + 1
}