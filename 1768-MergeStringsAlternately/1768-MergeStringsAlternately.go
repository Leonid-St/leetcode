// Last updated: 27.12.2026, 23:07:19
func mergeAlternately(word1 string, word2 string) string {
    p1, p2 := 0, 0
    result := ""
    for p1 < len(word1) && p2 < len(word2) {
        result = result + string(word1[p1]) + string(word2[p2])
        p1++
        p2++
    }

    for p1 < len(word1) {
        result =result +  string(word1[p1]) 
        p1++
    }

    for p2 < len(word2) {
        result =   result + string(word2[p2])
        p2++
    }

    return result
}