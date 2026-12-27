// Last updated: 27.12.2026, 23:10:49
func findMaxAverage(nums []int, k int) float64 {
    
    var average, result, sum float64

    l, r := 0, 0
    for r < k {

        sum += float64(nums[r])

        r++
    }

    average = sum / float64(k)

    result = average

    for r < len(nums) {

        sum += float64(nums[r])
        sum -= float64(nums[l])

        average = sum / float64(k)

        if average > result {
            result = average
        }

        l++
        r++
    }

    return result
}