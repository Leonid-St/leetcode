// Last updated: 27.12.2026, 23:05:32
func uniqueXorTriplets(nums []int) int {
    // set := make(map[int]struct{}, len(nums))
    
    // for _, n  := range nums {
    //     set[n] = struct{}{}
    // }

    // set2 := make(map[int]struct{}, len(set))

    // for i:= 0; i < len(nums); i++  {
    //     for j := i; j< len(set); j++  {
    //         set2[nums[i] ^ nums[j]] = struct{}{}
    //     }
    // }

    // set3 := make(map[int]struct{}, len(set2))

    // for n := range set2 {
    //     for n2 := range set {
    //         set3[n ^ n2] = struct{}{}
    //     }
    // } 

    // return len(set3)

    max := 0 
    for _, n := range nums {
        if n > max {
            max = n
        }
    }
    
    lenArr := 1
    for lenArr <= max {
        lenArr <<= 1
    }

    one, two, three :=  make([]bool,lenArr), make([]bool,lenArr), make([]bool,lenArr)

    for _, n := range nums {
        one[n] = true
        for i, exist  := range one {
            if exist {
                two[n^i] = true
            }
        }
    }

    for _, n := range nums {
        for i, exist := range two {
            if exist {
                three[i ^ n] = true
            }
        }
    }

    answer := 0

    for _, exist := range three {
        if exist {
            answer++
        }
    }

    return answer
}