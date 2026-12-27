// Last updated: 27.12.2026, 23:16:51
func twoSum(nums []int, target int) []int {
    m:=make(map[int]int)
    for i, num := range nums {
        compl:= target - num
        if j, ok:= m[compl]; ok && j != i {
            return []int{i, j}
        }
        
        m[num] = i
    }

    return []int{}
}