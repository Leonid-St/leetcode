// Last updated: 27.12.2026, 23:13:52
func reverseWords(s string) string {
    array := [][]rune{}
    runed:= []rune(s)
    word := []rune{}
    isSecondSpace := false

    firstRune := 0
    for {
      if runed[firstRune] != ' ' {
        break
      }  
      firstRune++
    }

    lastRune := len(runed) - 1
    for {
        if runed[lastRune] != ' '{
        break
      }  
      lastRune--
    }


    for i := firstRune; i <= lastRune; i++ {
        r := runed[i]
        if unicode.IsLetter(r) || unicode.IsDigit(r) {
            word = append(word, r)
            isSecondSpace = false
        } else if isSecondSpace == false {
            array = append(array, word)
            word = []rune{}
            isSecondSpace = true
        }
    }

    result := ""

    result += string(word)

    for i := len(array) - 1; i >= 0; i-- {
        result += " " + string(array[i]) 
    }

    return result
}