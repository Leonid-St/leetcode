// Last updated: 27.12.2026, 23:15:29
func maxSubArray(nums []int) int {

    max := nums[0]

    currentMax := nums[0] 

    for i := 1; i < len(nums); i++ {
        if nums[i] > currentMax + nums[i] {
            currentMax = nums[i]
        } else {
            currentMax = currentMax + nums[i]
        }

        if max < currentMax {
            max = currentMax
        }
    } 

    return max 
}