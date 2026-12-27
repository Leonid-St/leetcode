// Last updated: 27.12.2026, 23:15:49
func searchRange(nums []int, target int) []int {
    //[]
    n := len(nums)
    if n == 0 {
        return []int{-1,-1}
    }
    //[1]
    // target 1

    if n == 1 {
        if target == nums[0] {
            return []int{0, 0}
        } else {
            return []int{ -1, -1}
        }
    } 

    firstSeen:= -1

    var mid int 
    left , right := 0, n - 1 

    for left <= right {
        mid = left + ( right - left) / 2
        if nums[mid] == target && (mid == 0 || nums[mid - 1] != target) {
            firstSeen = mid
            break
        } else if nums[mid] == target || nums[mid] > target {
            right = mid - 1
        } else {
            left = mid + 1
        }
    } 

    secondSeen := -1 

    left , right = 0, n - 1 
    for left <= right {
        mid = left + ( right - left) / 2
        if nums[mid] == target && (mid == n - 1 || nums[mid + 1] != target) {
            secondSeen = mid
            break
        } else if target == nums[mid]  || nums[mid] < target {
            left = mid + 1
        } else {
            right = mid - 1
        } 
    } 

    return []int{firstSeen, secondSeen}
}