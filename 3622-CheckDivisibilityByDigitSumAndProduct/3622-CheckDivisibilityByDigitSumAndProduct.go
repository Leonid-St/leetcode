// Last updated: 27.12.2026, 23:05:18
func checkDivisibility(n int) bool {
    if n < 10 {
        return false
    }
    sumDigits := 0 
    productDigits := 1
    n2 := n

    for n2 != 0 {
        num := n2 % 10
        sumDigits += num
        productDigits *= num

        n2 /= 10
    }
    if n % (sumDigits + productDigits) == 0  {
        return true
    }

    return false

}