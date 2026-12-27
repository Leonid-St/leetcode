// Last updated: 27.12.2026, 23:05:45
func isBalanced(num string) bool {
    sumOdd := 0
    sumEven := 0

    parced := 0

    for i, n := range num {

        parced = int(n - '0')
        
        if (i + 1) % 2 == 0 {
            sumOdd += parced
        } else {
            sumEven += parced
        }
    }

    return sumOdd == sumEven
}