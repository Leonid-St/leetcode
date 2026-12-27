// Last updated: 27.12.2026, 23:08:53
func gcdOfStrings(str1 string, str2 string) string {
    // 1: find minimal str
    l1, l2 := len(str1), len(str2)
    base := str2
    if l1 < l2 {
        base = str1
    }

    // 2: check every str 
    smallest := len(base)
    for i := smallest; i >= 1; i-- {
        if l1 % i > 0 || l2 % i > 0 {
            continue
        } 

        n1, n2 := l1 / i , l2 / i

        localBase := base[:i]

        if strings.Repeat(localBase, n1) == str1 && strings.Repeat(localBase,n2) == str2 {
            return str1[:i]
        }
    }

    return ""
}