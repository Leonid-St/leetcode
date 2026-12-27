// Last updated: 27.12.2026, 23:12:36
func removeDuplicateLetters(s string) string {
    // Input: s = "cbacdcbc"
    // Output: "acdb"
    // Input: s = "bcabc"
    // Output: "abc"
    
    runed := []rune(s)

    counts := map[rune]int{}
    
    for _, r := range runed {
        counts[r]++
    }

    answer := []rune{}

    stacked := map[rune]struct{}{}

    for _, r := range runed {
        counts[r]--
        if len(answer) == 0 {
            answer = append(answer, r)
            stacked[r] = struct{}{}
        } else {
            if _, ok := stacked[r]; ok {
                continue
            }

            for len(answer) > 0 && answer[len(answer) - 1] - 'a' > r - 'a' && counts[answer[len(answer) - 1]] > 0 {
                delete(stacked, answer[len(answer) - 1 ] )
                answer = answer[:len(answer) - 1]
            }

            answer = append(answer, r)
            stacked[r] = struct{}{}

        }
    }

    return string(answer)
}