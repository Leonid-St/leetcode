// Last updated: 27.12.2026, 23:06:21

func partitionString(s string) int {
    // ab ac ab a
    m := make(map[byte]struct{})

    count := 1
    for i := 0; i < len(s); i++ {
        
        if _, ok := m[s[i]]; ok {
            count++
            clear(m)
            m[s[i]] = struct{}{}
        } else {
            m[s[i]] = struct{}{}
        }

    }

    return count
}