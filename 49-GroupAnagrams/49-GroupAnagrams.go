// Last updated: 27.12.2026, 23:15:32
import "slices"
func groupAnagrams(strs []string) [][]string {
    
    resMap:= make(map[string][]string)

    for _, s := range strs {
        runes := []rune(s)
        slices.Sort(runes)
        key := string(runes)
        resMap[key] = append(resMap[key], s)
    }
    
    result := make([][]string,len(resMap))

    i:=0
    for _,v := range resMap {
        result[i] = v
        i++
    }

    return result
}