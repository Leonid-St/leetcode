// Last updated: 27.12.2026, 23:15:17
func lengthOfLastWord(s string) int {
    runed := []rune(s)
    word := []rune{}
    indexStart := len(runed) - 1  
    for i := len(runed) - 1; i >= 0; i-- {
        if unicode.IsLetter(runed[i]){
            indexStart = i
            break
        } 
    }
    for i := indexStart; i >= 0; i-- {
        if unicode.IsLetter(runed[i]){
            word = append(word, runed[i])
        } else {
            break
        }

    }

    return len(word)
}