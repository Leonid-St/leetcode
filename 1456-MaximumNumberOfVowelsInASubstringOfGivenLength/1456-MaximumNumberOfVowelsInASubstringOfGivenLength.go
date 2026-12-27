// Last updated: 27.12.2026, 23:08:05
func maxVowels(s string, k int) int {

    answer := 0

    isVowel := func (c byte) bool {
        if c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u' {
            return true
        }
        return false
    }

    count := 0
    i := 0
    for i < k  {
        if isVowel(s[i]) {
            count++
        }

        i++
    }

    if count > answer {
        answer = count
    }

    
    l, r := 0, i

    for r < len(s) {
        
        if isVowel(s[l]) {
            count--
        }

        if isVowel(s[r]) {
            count++
        } 

        if count > answer {
            answer = count
        }
        r++
        l++
    }

    return answer
}