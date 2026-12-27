// Last updated: 27.12.2026, 23:10:03
func partitionLabels(s string) []int {
    m := make(map[rune]int)
    for i, c := range s {
        m[c] = i  
    }

    res := make([]int, 0)
    start, end := 0, 0

    for i, c:= range s {
        pos := m[c]

        if end < pos {
            end = pos
        }

        if i == end {
            res = append(res, end - start + 1)
            start = i + 1
        } 
    }

    return res
}