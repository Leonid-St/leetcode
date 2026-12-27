// Last updated: 27.12.2026, 23:12:54
func missingNumber(nums []int) int {
    sumNums := 0 
    for _,n := range nums {
        sumNums += n
    }

    return (len(nums) * ( len(nums) + 1 ) / 2)  - sumNums

}