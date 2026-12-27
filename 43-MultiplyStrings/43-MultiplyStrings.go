// Last updated: 27.12.2026, 23:15:44
func multiply(num1 string, num2 string) string {
// 1 2 3
// 4 5 6
// lenAnswer len(num1) + len(num2) = 6
    if num1 =="0" || num2 == "0"{
        return "0"
    }
    lenNum1 := len(num1)
    runnedNum1 := []rune(num1)
    lenNum2 := len(num2)
    runnedNum2 := []rune(num2)
    lenAnswer := lenNum1 + lenNum2
    //1) reverse num1 
    for i,j:= 0, lenNum1 - 1; i < j; i,j = i+1, j-1 {
        runnedNum1[i] , runnedNum1[j] = runnedNum1[j], runnedNum1[i]
    } 

    for i,j := 0, lenNum2 - 1 ; i < j; i,j = i+1, j-1 {
        runnedNum2[i] , runnedNum2[j] = runnedNum2[j], runnedNum2[i]
    } 

    fmt.Println(string(runnedNum1))
    fmt.Println(string(runnedNum2))

    answer := make([]rune, lenAnswer)
    for  i :=  range lenAnswer {
        answer[i] = '0'
    }

    // 1 2 3
    // 4 5 6
    //
    // -> 3 2 1
    // -> 6 5 4
    //
    // 3*6 = 18 + 0 carry = 18 -> 18 / 10 = 1, 18 % 10 = 8
    //
    // 8 1 0 0 0 0 + 1 carry
    // 
    // 2 * 6 = 12 + 1 carry = 13 -> 13 / 10 = 1, 13 % 10 / 3
    // 8 1+3=4 1 0 0 0 -> 8 4 1 0 0 0
    // 1 * 6 = 6 + 1 = 7 , 7 / 10 = 0, 7 % 10 = 7
    // 8 4 8 0 0 0
    //--
    // 3 * 5 = 15 + 0 carry -> 15/10 = 1, 15 % 10 = 5
    // 
    for iNum2 := 0; iNum2 < lenNum2; iNum2++ {
        number2 := runnedNum2[iNum2] - '0'
        for iNum1 := 0; iNum1 < lenNum1; iNum1++ {
            iAnswer := iNum1 + iNum2
            carry := answer[iAnswer] - '0'
            number1 := runnedNum1[iNum1] - '0'
            n :=  number2 * number1 
            if carry != '0'{
                n += carry
            }

            carry = n / 10
            answer[iAnswer] = rune(n % 10) + '0'
            answer[iAnswer+1] += rune(carry) 
        } 
    }  
    if answer[lenAnswer - 1] == '0' {
        answer = answer[:lenAnswer - 1]
    }
    lenAnswer = len(answer)
    for i,j := 0,lenAnswer - 1; i < j; i,j = i+1, j-1 {
        answer[i], answer[j] = answer[j], answer[i]
    }
    
    return string(answer)

}