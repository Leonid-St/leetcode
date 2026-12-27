// Last updated: 27.12.2026, 23:11:45
func longestPalindrome(s string) int {

    countMap := make(map[rune]struct{})

    result:=0

    for _, char := range s {
        if _, ok := countMap[char]; ok {
            delete(countMap, char)
            result += 2
        } else {
            countMap[char] = struct{}{}
        }
    }

    if len(countMap) > 0 {
        result++
    }

    return result
}