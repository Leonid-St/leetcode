// Last updated: 27.12.2026, 23:06:26
func removeStars(s string) string {
    stack := make([]rune,0,len(s))
    for _, r := range s {
        if r != '*' {
            stack = append(stack, r)
        } else {
            stack = stack[:len(stack) - 1]
        }
    }

    return string(stack)
}