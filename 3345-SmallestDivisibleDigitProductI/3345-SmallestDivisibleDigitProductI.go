// Last updated: 27.12.2026, 23:05:47
func smallestNumber(n int, t int) int {

    getDigits := func(n int) []int {
        nums := []int{}
        for n > 0 {
           nums =  append(nums, n % 10 )
           n /= 10
        }

        return nums
    }

    var nums[] int
    var product int
    for {
        nums = getDigits(n)
        product = 1
        for _, n := range nums {
            product *= n
        }
        if product % t == 0 {
            return n
        } 

        n++
    }

    return n
}