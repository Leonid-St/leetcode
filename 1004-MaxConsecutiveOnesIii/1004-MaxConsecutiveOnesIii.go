// Last updated: 27.12.2026, 23:09:05
func longestOnes(nums []int, k int) int {
    left := 0
    curr := 0
    answer := 0
    for right := range len(nums) {
        if nums[right] == 0 {
            curr++
        }

        for curr > k {
            if nums[left] == 0 {
                curr--
            }

            left++
        }

        if (right - left) + 1 > answer {
            answer = (right - left) + 1 
        }
    }

    return answer
}