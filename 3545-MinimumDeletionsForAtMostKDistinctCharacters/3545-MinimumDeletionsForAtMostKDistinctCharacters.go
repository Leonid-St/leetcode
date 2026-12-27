// Last updated: 27.12.2026, 23:05:25
// func randomEntry[K comparable, V any](m map[K]V) (K, V) {
// 	for k, v := range m {
// 		return k, v
// 	}
// 	var zeroK K
// 	var zeroV V
// 	return zeroK, zeroV
// }

func minDeletion(s string, k int) int {
    // m := map[rune]int{}
    // for _, r := range s {
    //     m[r]++
    // }
    // answer := 0


    // for len(m) > k {
        
    //     minK, min := randomEntry(m)
    //     for k2, v2 := range m {
    //         if v2 < min {
    //             min = v2
    //             minK = k2
    //         }
    //     }

        
    //     answer += min
    //     delete(m, minK)
    // }

    freq := make([]int, 26)
    for _, r := range s {
        freq[int(r - 'a')]++
    }
    slices.Sort(freq)

    answer := 0
    
    for i := 0; i < 26 - k ; i++ {
        answer += freq[i]
    } 

    return answer
}