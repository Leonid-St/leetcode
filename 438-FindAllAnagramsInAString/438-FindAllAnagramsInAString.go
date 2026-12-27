// Last updated: 27.12.2026, 23:11:30
func findAnagrams(s string, p string) []int {
    //Input: s = "cbaebabacd", p = "abc"
    //Output: [0,6]
    //
    if len(p) > len(s) {
        return []int{}
    }

    left, right := 0, len(p) - 1

    freqS:= make(map[rune]int,len(s))
    freqP:= make(map[rune]int,len(p))

    result := make([]int, 0)
    for _, c := range s[:right+1] {
        freqS[c]++
    }

    for _, c := range p {
        freqP[c]++
    }

    if maps.Equal(freqS, freqP) {
        result= append(result, left)
    }

    right++ 

    for right < len(s) {
        leftChar:= rune(s[left])
        freqS[leftChar]--
        if freqS[leftChar] == 0 {
            delete(freqS, leftChar)
        }
        freqS[rune(s[right])]++
        if maps.Equal(freqS, freqP) {
            result= append(result, left + 1)
        }

        right++
        left++
    }
    
    return result
}