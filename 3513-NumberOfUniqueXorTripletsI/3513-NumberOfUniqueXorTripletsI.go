// Last updated: 27.12.2026, 23:05:29
func uniqueXorTriplets(nums []int) int {
    if len(nums) < 3 {
        return len(nums)
    } 

    return 1 << bits.Len(uint(len(nums)))
}