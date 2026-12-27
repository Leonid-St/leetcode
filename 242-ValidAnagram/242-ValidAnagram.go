// Last updated: 27.12.2026, 23:13:00
func isAnagram(s string, t string) bool {
    sMap:=make(map[rune]int)

    tMap:= make(map[rune]int)

    for _,c := range s {
        sMap[c]++
    }

    for _, c:= range t{
        tMap[c]++
    }

    return maps.Equal(tMap,sMap)
}