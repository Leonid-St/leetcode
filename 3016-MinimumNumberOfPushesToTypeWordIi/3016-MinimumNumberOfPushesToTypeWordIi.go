// Last updated: 27.12.2026, 23:06:02
import "slices"
func minimumPushes(word string) int {
    type key struct {
        Count int
        NumberInLine int
    }

    counts := [26]*key{}

    for _, r := range word {
        a := counts[r - 'a']
        if a != nil {
            counts[r - 'a'].Count++
        } else {
            counts[r - 'a'] = &key {
                Count : 1,
            }
        }
    }
    withoutNil := []*key{}
    for _, r := range counts {
        if r != nil {
            withoutNil = append(withoutNil, r)
        }
    }

    slices.SortFunc(withoutNil, func(a,b *key)int {
        return cmp.Compare(b.Count, a.Count)
    })

    numberInLine := 1
    hasPrinted := 0

    for i:= range withoutNil {
        withoutNil[i].NumberInLine = numberInLine
        hasPrinted++
        if hasPrinted == 8 {
            hasPrinted = 0
            numberInLine++
        }
        
    }

    answer := 0

    for _, a :=  range withoutNil {
        answer += a.Count * a.NumberInLine
    }

    return answer
}