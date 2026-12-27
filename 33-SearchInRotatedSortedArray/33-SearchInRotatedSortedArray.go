// Last updated: 27.12.2026, 23:15:51
func search(nums []int, target int) int {
    // 1 2 3 4 5
    // 5 4 1 2 3
    // 9 8 7 6 1
    // 1 3
    left , right := 0, len(nums) - 1 
    var mid int
    for left < right {
        mid = left + (right - left ) / 2 

        if nums[mid] <= nums[right] {
            right = mid 
        } else {
            left = mid + 1
        }
    }

    paivot := left
    
    left, right = 0,  len(nums) - 1 
    var realMid int
    n := len(nums)
    for left <= right {
        mid  = left + (right-left) / 2
        realMid = (mid + paivot) % n
        if nums[realMid] == target {
            return realMid
        } else  if nums[realMid] < target {
            left = mid +1
        } else {
            right = mid -1
        }
    }

    return -1
}