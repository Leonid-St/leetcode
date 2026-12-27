// Last updated: 27.12.2026, 23:06:39
func subArrayRanges(nums []int) int64 {
    lenNums := len(nums)
    var sum int64 = 0
    for i := 0; i < lenNums; i++ {
        var min int64 = int64(nums[i])
        var max int64 = int64(nums[i])
        for j := i; j < lenNums; j++ {
            var x int64 = int64(nums[j])
            if x < min {
                min = x
            }
            if x > max {
                max = x
            }
            sum += max - min
        }
    }

    return sum
}