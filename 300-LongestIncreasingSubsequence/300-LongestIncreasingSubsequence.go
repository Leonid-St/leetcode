// Last updated: 27.12.2026, 23:12:43
func lengthOfLIS(nums []int) int {
   //[0,1,0,3,2,3]
    result := 1
    longest := make([]int,len(nums))

    for i := range nums {
        longest[i] = 1
    }

    for  i := 1; i < len(nums); i++ {
        for j:= 0; j < i; j++ {
            if nums[j] < nums[i] {
                longest[i] = max(longest[i],longest[j] + 1 )
                if result < longest[i] {
                    result = longest[i]
                }
            }
        }
    }

    return result
}

func max(a,b int) int {
    if a > b {
         return a 
    } 
    
    return b 
}