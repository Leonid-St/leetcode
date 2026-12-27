// Last updated: 27.12.2026, 23:07:05
func isPrefixString(s string, words []string) bool {
    lenS := len(s)
    lenWords := len(words)

    prefix := ""
    lenPrefix := 0
    for i:= 0; i< lenWords; i++ {
        prefix += words[i]
        lenPrefix += len(words[i])
        if lenPrefix > lenS {
            return false
        }
        if prefix == s {
            return true
        }
    }

    return false
}
