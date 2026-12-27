// Last updated: 27.12.2026, 23:09:08
func sortedSquares(nums []int) []int {
    //nums = [-4,-1,0,3,10]
    //Output: [0,1,9,16,100]
    n := len(nums)
    left, right:= 0, n - 1 
    pos:= n -1
    res:= make([]int, n)

    for left <= right {
        leftSq:= nums[left] * nums[left]
        rightSq:= nums[right] * nums[right]
        if leftSq > rightSq {
            res[pos] = leftSq
            left++
        } else {
           res[pos] = rightSq
           right--
        }

        pos--
    }

    return res
}