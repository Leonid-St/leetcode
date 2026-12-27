// Last updated: 27.12.2026, 23:11:00
func checkInclusion(s1 string, s2 string) bool {
    if len(s2) < len(s1){
        return false
    }
    freq1:= make(map[byte]int)
    freq2:= make(map[byte]int)

    left, right :=0 , len(s1)

    for i:=0; i < right ;i++ {
        freq1[s1[i]]++
    }

    
    for i:=0; i < right; i++ {
        freq2[s2[i]]++
    }

    bul:= maps.Equal(freq1,freq2)
    if bul {
        return true 
    } 

    for right < len(s2) {
        leftChar := s2[left]
        freq2[leftChar]--
        leftCharFreq := freq2[leftChar]
        if leftCharFreq == 0 {
            delete(freq2, leftChar)
        }

        freq2[s2[right]]++

        if maps.Equal(freq1,freq2){
            return true
        }

        left++
        right++
    }

    return bul
}