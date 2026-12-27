// Last updated: 27.12.2026, 23:08:38
func uniqueOccurrences(arr []int) bool {
    set := map[int]int{}

    for _, n := range arr {
        set[n]++
    }

    seen := map[int]struct{}{}

    for _, count := range set {
        if _, ok := seen[count]; ok {
            return false
        }
        seen[count] = struct{}{}
    }

    return true
}