// Last updated: 27.12.2026, 23:12:24
func reverseString(s []byte)  {

    lenS := len(s)-1
    i,j:=0,lenS
    for i < j {
        left := s[i]
        right:= s[j]
        s[lenS-i] = left
        s[i] = right
        i++
        j--
    }
}