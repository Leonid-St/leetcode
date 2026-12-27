// Last updated: 27.12.2026, 23:16:33
func isPalindrome(x int) bool {

    if x < 0 {
        return false
    }

    s := strconv.Itoa(x) // 1221 -> "1221" // 0 -> 1,  1 -> 2,  2 -> 2,  3 -> 3
    // 1234
    left, right := 0, len(s) - 1

    for left < right {

        if s[left] != s[right] {

            return false
        }

        left++ // left = left + 1

        right-- // right = right - 1
    }

    return true 
}