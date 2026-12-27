// Last updated: 27.12.2026, 23:04:47
func uniformArray(nums1 []int) bool {

    arr := make([]bool, 101)

    for _, n := range nums1 {
        arr[n] = true
    }

    mapOdd := make(map[int]struct{}, 101)

    successBuildOdd := true
    for _, n := range nums1 {
        if n % 2 != 0 {
            mapOdd[n] = struct{}{}
            continue
        }
        found := false
        for _,n2 := range nums1 {
            if n == n2 {
                continue
            }
            if n - n2 % 2 != 0 {
                if _, ok := mapOdd[n - n2]; !ok {
                    mapOdd[n - n2] = struct{}{}
                    found = true
                    break
                }
            }
        }
        if !found {
            successBuildOdd = false
        }
        // n - arr[j] != any fo arr[j]
    } 


    if successBuildOdd {
        return true
    }

    mapEven := make(map[int]struct{}, 101)

    for _, n := range nums1 {
        if n % 2 == 0 {
            mapEven[n] = struct{}{}
            continue
        }
        found := false
        for _,n2 := range nums1 {
            if n == n2 {
                continue
            }
            if n - n2 % 2 == 0 {
                if _, ok := mapEven[n - n2]; !ok {
                    mapEven[n - n2] = struct{}{}
                    found = true
                    break
                }
            }
        }
        if !found {
            return false
        }
        // n - arr[j] != any fo arr[j]
    } 

    return true
}