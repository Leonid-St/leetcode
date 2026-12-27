// Last updated: 27.12.2026, 23:12:10
func intersect(nums1 []int, nums2 []int) []int {
    set1 := make(map[int]int)
    for _,n := range nums1 {
        set1[n]++
    }


    set2 := make(map[int]int)
    for _,n := range nums2 {
        set2[n]++
    }   

    result := []int{}

    for k,v1 := range set1 {
        if v2,ok := set2[k]; ok {
            v:= min(v1, v2)
            for range v {
                result = append(result,k)
            }
        }
    }

    return result
}

func min(a,b int) int {
    if a < b {
        return a
    }
    
    return b
}