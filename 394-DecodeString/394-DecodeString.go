// Last updated: 27.12.2026, 23:11:52
func decodeString(s string) string {

    stack := make([]rune, 0, len(s) * 5)
    tmpRuned := make([]rune, 0, len(s) * 5)
    //aaa10[b10[abc]]cc
    for _, c := range s {
        if c == ']' {
            var sb strings.Builder
            for stack[len(stack) - 1] != '[' {
                sb.WriteRune(stack[len(stack) -1])
                stack = stack[:len(stack) - 1]
            }
            // remove '['
            stack = stack[:len(stack) - 1]
            tmpRuned = []rune(sb.String())
            for i, j := 0, len(tmpRuned) - 1; i < j; i, j = i+1, j-1 {
                tmpRuned[i], tmpRuned[j] =  tmpRuned[j], tmpRuned[i]
            }  
            //read number
            base := 1;
            n := 0
            for len(stack) != 0 && unicode.IsDigit(stack[len(stack) - 1]) {
                n += int((stack[len(stack) - 1] - '0' )) * base
                base *= 10
                stack = stack[:len(stack) - 1]
            }
            for range n {
                stack = append(stack,tmpRuned...)
            }

        } else {
            stack = append(stack, c)
        }
    }  

    return string(stack)
}