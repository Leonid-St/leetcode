// Last updated: 27.12.2026, 23:14:02
func singleNumber(nums []int) int {
    result:=0
    for _,n := range nums{
        result = result ^ n
    }

    return result
}