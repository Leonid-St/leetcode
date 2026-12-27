// Last updated: 27.12.2026, 23:12:09
func isPerfectSquare(num int) bool {
    if num < 2 {
        return true
    }
    left, right := 1, num / 2

    for left <= right {
        mid := left + (right - left )/ 2
        if mid * mid == num {
            return true
        } else if mid * mid < num {
            left = mid +1
        } else {
            right = mid - 1
        }
    }

    return false
}