// Last updated: 27.12.2026, 23:08:52
func smallestSubsequence(s string) string {
    counts := map[rune]int{}

    for _, r := range s {
        counts[r]++
    }

    answer := []rune{}

    stacked := map[rune]struct{}{}

    for _, r := range s {
        counts[r]--

        if len(answer) == 0 {
            answer = append(answer, r)
            stacked[r] = struct{}{}
            continue
        }

        if _, ok := stacked[r]; ok {
            continue
        }

        for len(answer) > 0 && answer[len(answer) - 1] - 'a' > r - 'a' && counts[ answer[len(answer) - 1] ] > 0 {
            delete(stacked, answer[len(answer) - 1] )
            answer = answer[:len(answer) - 1]
        }
        
        answer = append(answer, r)
        stacked[r] = struct{}{}

    }

    return string(answer)

}