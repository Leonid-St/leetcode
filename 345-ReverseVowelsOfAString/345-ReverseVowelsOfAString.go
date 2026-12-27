// Last updated: 27.12.2026, 23:12:21
func reverseVowels(s string) string {
    runed := []rune(s)
    isVowels := func( x rune ) bool {
        if x == 'a' || x == 'e' || x == 'i' || x == 'o' || x == 'u' ||
        x == 'A' || x == 'E' || x == 'I' || x == 'O' || x == 'U' {
            return true
        }

        return false
    }

    l ,r := 0, len(runed) - 1

    for l < r && l < len(runed) && r >= 0 {
        if !isVowels(runed[l]) && !isVowels(runed[r]){
            r--
            l++
        } else if isVowels(runed[l]) && isVowels(runed[r]) {
            runed[l] , runed[r] = runed[r], runed[l]
            l++
            r--
        } else if isVowels(runed[l]) && !isVowels(runed[r]) {
            r--
        } else if !isVowels(runed[l]) && isVowels(runed[r]) {
            l++
        }
    }

    return string(runed)
}