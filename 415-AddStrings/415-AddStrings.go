// Last updated: 27.12.2026, 23:11:40
func addStrings(num1 string, num2 string) string {
    p1 , p2  := len(num1) - 1, len(num2) - 1 

    carry := 0 
    var x1, x2, value, sum int

    result := ""
    for p1 >=0 || p2 >=0 {
        x1, x2 = 0, 0
        if p1 >= 0 {
            x1 = int(num1[p1] - '0')
        } 

        if p2 >= 0 {
            x2 = int(num2[p2] - '0')
        } 
        
        value = x1 + x2 + carry

        sum = value % 10 

        carry = value / 10

        result = strconv.Itoa(sum) + result

        p1--
        p2--
    }

    if carry != 0 {
        return strconv.Itoa(carry) + result
    }

    return result
}