// Last updated: 27.12.2026, 23:06:13
func distance(nums []int) []int64 {

    m := make(map[int][]int)

    result := make([]int64, len(nums))

    for i,n:= range nums {
        m[n] = append(m[n],i)

    }

    // sum := 0 

    for _, arr :=range m {
        totalSum:=0

        for _, a := range arr {
            totalSum += a
        }
        // Input: nums = [1,1,3,1,1,2]
        // 0 -1 + 0-2 + 0-3 = 6 
        // 1-1 + 1-3 + 1-4 = 5 
        //  3 - 0 + 3-1 + 3-4 = 6 
        // 4-0 + 4-1 + 4-3 = 8
        // 6 5 0 6 8 0
        // 1: 0 1 3 4 
        // 3: 2
        // 2: 5
        leftSum:=0
        for i, a := range arr {
            rightSum := totalSum - a - leftSum

            left := a * i - leftSum
            right := rightSum - a * (len(arr) - 1 - i )
            result[a] = int64(left) + int64(right)
            leftSum = leftSum + a
        }
    }
    
    return result 
}

// func abc(a int) int {
//     if a > 0 {
//         return a
//     }

//     return -a
// }