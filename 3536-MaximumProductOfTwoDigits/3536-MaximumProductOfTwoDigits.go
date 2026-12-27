// Last updated: 27.12.2026, 23:05:26
func maxProduct(n int) int {
    // str := strconv.Itoa(n) 
    // digits := make([]int, len(str))
    // max :=0
    
    // for i, r := range str {
    //     digits[i] = int(r - '0') 
    // }

    // for i := 0; i < len(digits); i++ {
    //     for j := i; j < len(digits); j++ {
    //         if i == j {
    //             continue
    //         }
    //         if digits[i] * digits[j] > max {
    //             max = digits[i] * digits[j]
    //         }
    //     } 
    // }

    // return max
    max1 := 0
    max2 := 0
    d:= 0


    for n > 0 {
        d = n % 10
        if d > max1{
            max2 = max1
            max1 = d
        } else if d > max2 {
            max2 = d
        }
        n /= 10
    }

    return max1 * max2
}