// Last updated: 27.12.2026, 23:07:51
func longestSubarray(nums []int) int {
    answer := 0
    zero:=0
    left := 0

    // идея в скользящем окне где мы держим ровно один нуль\
    lenNums := len(nums)
    for right := 0; right < lenNums; right++ {
        if nums[right] == 0 {
            zero++
        }

        if zero > 1 {
            if nums[left] == 0 {
                zero--
            }
            left++
        }

        if right - left + 1 > answer{
            answer = right - left + 1 
        }
        
    }

    return answer - 1
}