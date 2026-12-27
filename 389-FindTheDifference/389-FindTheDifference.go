// Last updated: 27.12.2026, 23:11:56
func findTheDifference(s string, t string) byte {
    mS := map[byte]int{}

    for i := 0; i < len(s); i++ {
        mS[s[i]]++
    }

    mT := map[byte]int{}

    for i := 0; i < len(t); i++  {
        mT[t[i]]++
    }

    for char, countT := range mT {
        if countS, ok := mS[char]; !ok || countS == countT - 1 {
            return char
        }
    }

    return 0
    
}