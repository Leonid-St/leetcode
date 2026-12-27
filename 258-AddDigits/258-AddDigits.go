// Last updated: 27.12.2026, 23:12:57
func addDigits(num int) int {
    sum := 0

    for num > 9 {

        for num != 0 {
            sum += num % 10
            num /= 10
        }
        num = sum
        sum = 0
    }

    return num
}