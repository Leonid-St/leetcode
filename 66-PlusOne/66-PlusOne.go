// Last updated: 27.12.2026, 23:15:04
func plusOne(digits []int) []int {
    //last := len(digits) - 1

    // [9], -> [1,0]
    // [9,9] -> [1,0,0]

    // digits[last]++

    // for last > 0 {
    //     if digits[last] == 10 {
    //         digits[last] = 0 
    //         digits[last - 1]++
    //     }
    //     last--
    // }

    // if digits[0] == 10 {
    //     digits[0] = 0
    //     digits = append([]int{1},digits...)
    // }

    // return digits











    last := len(digits) - 1

    for last >= 0 {
        if digits[last] == 9 {
            digits[last] = 0
            last--
        } else {
            digits[last]++

            return digits 
        }
    }
    
    if digits[0] == 0 {
        return append([]int{1}, digits...)
    } 

    return digits




}