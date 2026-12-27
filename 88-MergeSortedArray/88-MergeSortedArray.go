// Last updated: 27.12.2026, 23:14:35
func merge(nums1 []int, m int, nums2 []int, n int)  {
    i1 := 0
    i2 := 0
    result := make([]int,n+m)
    i:=0
    for i1 < m && i2 < n {
        if nums1[i1] < nums2[i2] {
            result[i] = nums1[i1]
            i++
            i1++
        } else {
            result[i] = nums2[i2]
            i++
            i2++
        }
    } 

    if i1 == m && i2 < n &&  i < len(nums1) {
        for j:=i2; j < n; j++ {
            result[i] = nums2[j]
            i++
        }
    } else if i2 == n && i1 < m &&  i < len(nums1) {
        for j:=i1; j < m; j++ {
            result[i] = nums1[j]
            i++
        }
    }

    for i, r := range result {
        nums1[i] = r 
    }

}
