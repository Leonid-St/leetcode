// Last updated: 27.12.2026, 23:06:06
func minimumPushes(word string) int {
    answer := 0
    for i := range word {
        answer += i / 8 + 1
    }

    return answer
}