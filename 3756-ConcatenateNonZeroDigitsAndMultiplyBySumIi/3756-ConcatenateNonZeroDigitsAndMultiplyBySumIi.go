// Last updated: 27.12.2026, 23:04:58
func sumAndMultiply(s string, queries [][]int) []int {
    answer := []int{}

    mod := 1000000007
    
    max_str := 100001

    pow10 := make([]int, max_str)

    pow10[0] = 1 

    for i := 1; i < max_str; i++ {
        pow10[i] = ( pow10[i - 1] * 10 ) % mod
    }

    lenS := len(s)

    prefixSum := make([]int, lenS + 1 )

    numberWithoutZero := make([]int, lenS + 1)

    countNotZero := make([]int, lenS + 1)

    //build prefixSum + numberWithoutZero + countNotZero
    for i := 0; i < lenS; i++ {
        digit := int( s[i] - '0')

        // zero already ignore
        prefixSum[i + 1] = (prefixSum[i] + digit) % mod
        
        //avoid zero 
        if digit > 0 {
            numberWithoutZero[i + 1] = (numberWithoutZero[i] * 10 + digit) % mod
            countNotZero[i + 1] = countNotZero[i] + 1
        } else {
            numberWithoutZero[i + 1] = numberWithoutZero[i]
            countNotZero[i + 1] = countNotZero[i]
        }

    }

    // make queries form builded arrayes
    //
    // А если бы запрос был не с начала строки? 
    // (Например, [l=1, r=3])Это кусок "203", 
    // где ответ должен быть 23 × 5 = 115.
    // Давайте быстро подставим индексы (l=1, после r+=1 станет r=4):
    // Не-нули: Len[4] - Len[1] → 3 - 1 = 2 (две цифры: 2 и 3).
    // Сдвиг левой части: B[1] * pow10[2] → 1 * 100 = 100. 
    // (Мы хотим «вычесть» единицу, которая стояла в начале строки).
    // Число x: B[4] - sub → 123 - 100 = 23. 
    // (Магия! Мы получили чистые 23 из куска "203").Сумма цифр: A[4] - A[1] → 6 - 1 = 5.
    for _, q := range queries {
        l := q[0]

        r := q[1] + 1

        digitsCount := countNotZero[r] - countNotZero[l]

        sub := (numberWithoutZero[l] * pow10[digitsCount]) % mod


        x := (numberWithoutZero[r] - sub) % mod

        if x < 0 { 
			// В Go (и в Python при определенных условиях) остаток от отрицательного 
			// числа может быть отрицательным. Корректируем его:
			x += mod 
		}


        ans := ( (prefixSum[r] - prefixSum[l]) * x ) % mod 

        answer = append(answer, ans )
    }

    return answer
}