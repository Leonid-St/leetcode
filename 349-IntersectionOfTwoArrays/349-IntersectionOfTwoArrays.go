// Last updated: 27.12.2026, 23:12:14
func intersection(nums1 []int, nums2 []int) []int {
    set1 := make(map[int]struct{})
    for _, n := range nums1  {
        set1[n] = struct{}{}
    }

    set2 := make(map[int]struct{})
    for _, n := range nums2  {
        set2[n] = struct{}{}
    }

    result := []int{}
    for k := range set1 {
        if _,ok := set2[k]; ok {
           result =  append(result, k)
        }
    }

    return result
}