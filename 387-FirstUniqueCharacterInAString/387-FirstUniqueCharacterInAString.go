// Last updated: 27.12.2026, 23:11:59
func firstUniqChar(s string) int {
    count := map[rune]int{}

    for _, char := range s {
        count[char]++
    }

    for i, char := range s {
        if count[char] == 1 {
            return i
        }
    }

    return -1
}