// Last updated: 27.12.2026, 23:13:40
func findPeakElement(nums []int) int {
    // [1,2,1,3,5,6,4]
    // [1,2,3,1]
    // [6,5,4,3,2,3,2]
    n := len(nums)
    if n == 1 {
        return 0
    }

    if n == 2 {
        if nums[0] > nums[1] {
            return 0
        } else {
            return 1
        }
    }

    left, right := 0, n - 1

    var mid int 

    for left <= right {
        mid = left + ( right - left ) / 2

        if mid != n - 1 && nums[mid + 1] > nums[mid]  {
            left = mid + 1
        } else if mid != 0 {
            right = mid - 1
        } else if mid == 0 || mid == n{
            break
        } 
    }

    return left
}