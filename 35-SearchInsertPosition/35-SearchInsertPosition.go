// Last updated: 27.12.2026, 23:15:47
func searchInsert(nums []int, target int) int {
    lenNums := len(nums)
    left , right := 0, lenNums - 1
    for left <= right {
        mid := (left + right) / 2 
        curValue:= nums[mid]
        if target == curValue {
            return mid
        } else if curValue < target {
            left = mid + 1 
        } else {
            right = mid - 1
        } 

    }

    return left
}