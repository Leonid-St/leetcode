// Last updated: 27.12.2026, 23:11:26
func findDisappearedNumbers(nums []int) []int {
    lenNums := len(nums) // = сумме всех элементов 
    check := make([]int, lenNums + 1)
    for i := 0; i < lenNums + 1; i++ {
        check[i] = i 
    }
    for i := 0; i < lenNums; i++{
        check[nums[i]] = -1
    }
    answer := []int{}

    for i:=1; i < len(check); i++ {
        if check[i] != -1 {
            answer = append(answer,check[i])
        }
    }

    return answer
}