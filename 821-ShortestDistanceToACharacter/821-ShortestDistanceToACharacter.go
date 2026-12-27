// Last updated: 27.12.2026, 23:09:52
func shortestToChar(s string, c byte) []int {
    result := make([]int,len(s))

    // 0->n
    pos := - len(s)
    for i:= range s {
        if s[i] == c {
            pos = i
        }
        result[i] = i - pos
    }

    // n->0 , if length < result[i] => result[i] = new length

    pos = len(s) * 2
    for i := len(s) - 1; i >= 0; i-- {
        if s[i] == c {
           pos = i
        }

        if result[i] > pos - i {
            result[i] = pos - i
        }


    }

	return result

}

func min(a,b int) int {
    if a < b {
        return a
    }

    return b
}