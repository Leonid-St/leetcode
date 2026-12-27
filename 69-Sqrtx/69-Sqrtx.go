// Last updated: 27.12.2026, 23:14:59
func mySqrt(x int) int {
    if x ==1 {
        return 1
    }
    left, right := 1, x / 2
    var mid int
    res := 0
    for left <= right {
        mid = left + (right - left) / 2
        if mid * mid == x {
            return mid
        } else if mid* mid < x {
            res = mid
            left = mid +1
        } else {
            right = mid -1
        }
    }

    return res 
}