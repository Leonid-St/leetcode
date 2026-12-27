// Last updated: 27.12.2026, 23:07:30
func closeStrings(word1 string, word2 string) bool {
    // set1 := map[rune]int{}
    // set2 := map[rune]int{}

    // for _, r := range word1 {
    //     set1[r]++
    // }

    // for _, r := range word2 {
    //     set2[r]++
    // }

    // set2Counts := map[int]rune{}
    // for r, count := range set2 {
    //     set2Counts[count] = r
    // }
    // counts := 0
    // for r, count := range set1 {
    //     if set2Counts[count] != r {
    //         if count == 1 {
    //             counts++
    //             if counts == 2 {
    //                 return true
    //             }
    //         } else {
    //             if _,  ok := set2[r]; ok {
    //                 return true
    //             }
    //         }


    //     }
    // }

    // return false

    if len(word1) != len(word2) {
        return false
    }

    arrWord1, arrWord2 := [26]int{}, [26]int{}

    //sort.Ints(arrWord1) sort.Ints(arrWord2)

    for _, r := range word1 {
        arrWord1[r - 'a']++
    }

    for _, r := range word2 {
        arrWord2[r - 'a']++
    }

    for i := 0; i < 26; i++ {
        if arrWord1[i] == 0 && arrWord2[i] > 0 || arrWord1[i] > 0 && arrWord2[i] == 0 {
            return false
        }
    }


    sort.Ints(arrWord1[:])
    sort.Ints(arrWord2[:])
    
    return arrWord1 == arrWord2 
}