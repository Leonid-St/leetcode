// Last updated: 27.12.2026, 23:10:55
func smallestFactorization(num int) int {
    if num < 10 {
        return num
    }

    // цифр должно быть как можно меньше в ответе ( smallets) поэтому мы берем самые большые числа сначало. 
    // так же крупные цифры должны стоять в конце. 
    // а маленькие в нацачле. 
    var answer int
    multiply := 1
    // идем с 9 до 2 и ищем множетели и собираем
    // answer из цифр  множетелей 
    for i := 9; i >= 2; i-- {
        for num % i == 0 {
            num /= i
            answer = multiply * i + answer
            multiply *= 10
        }
    }
    // Если после всех делений на цифры от 2 до 9 наше t всё еще > 1,
	// значит у t есть простые множители больше 7 (например, 11, 13).
	// Из цифр такое число собрать невозможно!
    if num > 1 {
        return 0
    }

    if answer > math.MaxInt32 {
        return 0
    }

    return answer

}