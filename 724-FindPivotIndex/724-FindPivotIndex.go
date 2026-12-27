// Last updated: 27.12.2026, 23:10:18
func pivotIndex(nums []int) int {
    // [1,7,3,6,5,6] ->  3
    // [2,1,-1] => 0 
    rightSum:=0
    for _, n := range nums {
        rightSum+=n
    }

    leftSum:= 0 
    for i, n := range nums {
        rightSum = rightSum - nums[i]
        if rightSum == leftSum {
            return i 
        }

        leftSum += n
    }


    return -1
}