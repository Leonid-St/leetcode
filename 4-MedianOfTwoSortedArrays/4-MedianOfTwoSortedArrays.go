// Last updated: 27.12.2026, 23:16:45
func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
    
    p1, p2 := 0, 0

    var v1, v2 int

    result := []int{}
    for p1 != len(nums1)  && p2 != len(nums2) {
        v1 = nums1[p1]
        v2 = nums2[p2]

        if v1 < v2 {
            result = append(result, v1)
            p1++
        } else {
            result = append(result, v2)
            p2++
        }
    }

    for p1 != len(nums1){
        result = append(result, nums1[p1])
        p1++
    }

    for p2 != len(nums2){
        result = append(result, nums2[p2])
        p2++
    }

    fmt.Println(result)

    if len(result) % 2 == 0 {
        idx := (len(result) / 2)

        return ( float64(result[idx - 1]) + float64(result[idx]) ) / 2

    } else {
        return float64(result[ (len(result) / 2) ])

    }

}