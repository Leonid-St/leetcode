// Last updated: 27.12.2026, 23:12:02
func canConstruct(ransomNote string, magazine string) bool {
    countM := map[rune]int{}

    for _, c := range magazine {
        countM[c]++
    }

    countR := map[rune]int{}

    for _, c := range ransomNote {
        countR[c]++
    }

    for char, cR := range countR {
        cM, ok := countM[char]
        if !ok || cR > cM {
            return false
        }

    }

    return true
}