// Last updated: 27.12.2026, 23:15:59
func strStr(haystack string, needle string) int {
    lenH := len(haystack)

    lenN := len(needle)

    for i := 0; i <= lenH - lenN; i++ {
        if haystack[i:i + lenN] == needle {
            return i
        }
    }

    return -1

}