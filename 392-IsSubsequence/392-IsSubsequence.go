// Last updated: 27.12.2026, 23:11:55
func isSubsequence(s string, t string) bool {
    if len(s) == 0 {
        return true
    }

    if len(s) == 0  && len(t) == 0 {
        return true
    }

    if len(t) == 0  {
        return false
    }

    if len(t) == 1 && len(s) == 1 {
        if s[0] == t[0] {
            return true
        } else {
            return false
        }
    }

    i, j := 0, 0
    var charS, charT byte

    for j < len(t) {
        if i == len(s) {
            return true
        }
        charS = s[i] 
        charT = t[j]
        if charS == charT {
            i++
            j++
        } else {
            j++
        }

    }

    if i == len(s) {
            return true
    } 
    
    return false
}