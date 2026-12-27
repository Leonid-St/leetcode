// Last updated: 27.12.2026, 23:11:42
func thirdMax(nums []int) int {
    max1 := nums[0]
    for _,n := range nums {
        if n > max1 {
            max1 = n 
        }
    }

    var max2 *int
    for _,n := range nums {
        if  n < max1 {
            if max2 == nil || n > *max2 {
                tmp := n
                max2 = &tmp
            }
        }
    }

    if max2 == nil {
        return max1
    }

    var max3 *int

    for _,n := range nums {
        if  n < *max2 {
            if max3 == nil || n > *max3  {
                tmp := n
                max3 = &tmp
            }
        }
    }

    if max3 != nil {
        return *max3
    }

    return max1
}