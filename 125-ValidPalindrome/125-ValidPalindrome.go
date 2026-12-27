// Last updated: 27.12.2026, 23:14:05
func isPalindrome(s string) bool {
    if s == " "{
        return true
    }

    s = strings.ToLower(s)
    s = strings.ReplaceAll(s," ", "")
    left, right :=0, len(s)-1
    for left < right {
        if !unicode.IsLetter(rune(s[left])) && !unicode.IsDigit(rune(s[left])){
            left++
            continue
        }

        if !unicode.IsLetter(rune(s[right])) &&  !unicode.IsDigit(rune(s[right])){
            right--
            continue
        }

        if s[left] != s[right]{
            return false
        }

        left++
        right--
    }

    return true
}