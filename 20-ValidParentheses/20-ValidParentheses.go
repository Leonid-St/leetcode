// Last updated: 27.12.2026, 23:16:12
func isValid(s string) bool {
    if s == "" {
        return  false
    }
    stack := make([]rune,0)

   // matchOpenToClose := make(map[rune]rune)

  //  matchOpenToClose['{'] = '}'
  //  matchOpenToClose['['] = ']'
   // matchOpenToClose['('] = ')'

    isOpen:=func(c rune) bool{
        if c =='{' || c =='[' || c == '('{
            return true
        }

        return false
    }

    isClose:= func (c rune) bool {
        if c == '}'  || c == ']' || c ==')' {
            return true
        }

        return false
    }


        // {([])}
    for _, c := range s {
        if isOpen(c) {
            stack  = append(stack, c)
        } else if isClose(c) {
            if len(stack) == 0 {
                return false
            }
            lastIndex := len(stack) - 1
            charOpen := stack[lastIndex]
            if charOpen =='[' && ']' != c {
                return false
            } else if charOpen =='{' && '}' != c  {
                return false
            } else if charOpen =='(' && ')' != c  {
                return false
            }
            stack = stack[:lastIndex]

        }
    }    

    return len(stack) == 0 
}