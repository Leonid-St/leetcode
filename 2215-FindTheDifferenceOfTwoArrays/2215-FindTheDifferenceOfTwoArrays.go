// Last updated: 27.12.2026, 23:08:34
func findDifference(nums1 []int, nums2 []int) [][]int {
    mapa1:= make(map[int]struct{},len(nums1) )

    for _, n := range nums1 {
        mapa1[n] = struct{}{}
    }

    mapa2:= make(map[int]struct{},len(nums2) )

    for _, n := range nums2 {
        mapa2[n] = struct{}{}
    }

    answer1 := []int{}

    for n := range mapa1 {
        if _, ok := mapa2[n]; !ok {
            answer1 = append(answer1, n)
        }
    }


    answer2 := []int{}

    for n := range mapa2 {
        if _, ok := mapa1[n]; !ok {
            answer2 = append(answer2, n)
        }
    }

    return [][]int{answer1,answer2}

}