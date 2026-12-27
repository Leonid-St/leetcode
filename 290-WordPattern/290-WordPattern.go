// Last updated: 27.12.2026, 23:12:46
func wordPattern(pattern string, s string) bool {
    m := map[string]string{}

    i:= 0 

    j:= 0

    sArray := strings.Split(s," ")

    var word, p string

    words := map[string]string{}

    if len(pattern) != len(sArray) {
        return false
    }

    for i < len(pattern) {

        p = string(pattern[i])

        word = sArray[j]

        j++
        i++


        if first, ok := m[p]; ok {
            if first != word {
                return false
            }
        } else if first, ok := words[word]; ok {
            if first != p {
                return false
            }
        } else {
            m[p] = word
            words[word] = p
        }

    }

    return true
}