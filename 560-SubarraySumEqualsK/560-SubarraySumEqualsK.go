// Last updated: 27.12.2026, 23:11:03
func subarraySum(nums []int, k int) int {
    //   1 1 1 1 ,  k=2
    // 0 1 2 3 4 
    // {0:1} , {1:1} ->
    // {0:1} , {1:1} , {2:1} ->
    // {0:1} , {1:1} , {2:1} , {3:1}
    // {0:1} , {1:1} , {2:1} , {3:1} , {4:1}

    m := make(map[int]int)
    m[0] = 1
    sum:=0
    res:=0
    for _, n := range nums {
        sum += n
        if count, ok :=m[sum-k]; ok {
            res += count
        }

        if v, ok :=m[sum]; ok {
            m[sum] = v + 1
        } else {
            m[sum] = 1
        }

    }

    return res
}