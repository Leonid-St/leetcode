// Last updated: 27.12.2026, 23:16:37
func longestPalindrome(s string) string {
    // a b b a d
    // o w e w b    
    lenPalidrom := func(left, right int) string {
        for left >= 0 && right < len(s) && s[right] == s[left] {
            left--
            right++
        }

        return s[ left + 1 : right ]
    }

    maxP := ""

    localLongest := ""

    for i := 0; i < len(s); i++ {

        s1 := lenPalidrom(i,i)

        s2 :=  lenPalidrom(i, i + 1)

        localLongest = ""

        if len(s1) > len(s2) {
            localLongest =  s1
        } else {
            localLongest = s2
        }

        if len(localLongest) > len(maxP) {
            maxP = localLongest
        }

    }
    
    return maxP
}