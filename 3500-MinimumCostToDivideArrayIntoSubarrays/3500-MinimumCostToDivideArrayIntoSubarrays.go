// Last updated: 27.12.2026, 23:05:42
func minimumCost(nums []int, cost []int, k int) int64 {
    // nums := 1 2 3
    // cost := 1 2 3
    // k = 2
    // 
    // SUM nums[0..r] * r * i
    // + 
    // SUM cost[l..r]
    // -> min
    
    // 1) create prefix sum 
    L := len(nums)
    
    prefixSumNums := make([]int64, L + 1 )
    prefixSumCost := make([]int64, L + 1 )
    //  1,2,3,4
    //  0 1 2 3 4 
    // all tax

    //totalTax := int64(k) * prefixSumCost

    for i := 1; i < L + 1; i++ {
        prefixSumNums[i] = prefixSumNums[i - 1] + int64( nums[i - 1] )  
        prefixSumCost[i] = prefixSumCost[i - 1] + int64( cost[i - 1] ) 
    }

    // useDP
    const inf int64 = int64(1 << 62)  
    // минимальная цена для первых i элементов - запоминаем минимумы
    f := make([]int64, L + 1)

    for i := 1; i < L + 1; i++ {

        f[i] = inf
        for j:=0; j < i; j++ {
            costL_R := prefixSumCost[i] - prefixSumCost[j] 

            baseCost := prefixSumNums[i] * costL_R
            tailTax := int64(k) * ( prefixSumCost[L] - prefixSumCost[j])

            fullCost := baseCost + tailTax + f[j]
            if fullCost < f[i]{
                f[i] = fullCost
            }
        }

    }
    //
    return f[L]
}