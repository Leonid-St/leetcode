// Last updated: 27.12.2026, 23:05:39
import 	"sort"

func smallestPalindrome(s string) string {
    runed := []rune(s)

    sort.Slice(runed[:len(runed) / 2], func(i,j int) bool {
        return runed[i] < runed[j]
    })

    for i := 0; i < len(runed) / 2; i++ {
        runed[len(runed) - 1 - i]= runed[i]
    } 

    return string(runed)
}