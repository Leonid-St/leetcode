// Last updated: 27.12.2026, 23:10:32
func validPalindrome(s string) bool {
    l, r := 0, len(s) - 1
    isdeletedLeft := false
    leftWrong := false
    for l < r {
        if s[l] != s[r]{
            if isdeletedLeft {
                leftWrong = true
                break
            }
            isdeletedLeft = true
            l++
            continue
        }
        l++
        r--
    }

    if !leftWrong {
        return true
    }

    l, r = 0, len(s) - 1
    isdeletedRight := false
    for l < r {
        if s[l] != s[r]{
            if isdeletedRight {
                return false
            }
            isdeletedRight = true
            r--
            continue
        }
        l++
        r--
    }

    return true
}