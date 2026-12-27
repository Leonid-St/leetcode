// Last updated: 27.12.2026, 23:09:47
func backspaceCompare(s string, t string) bool {
    var stackS []byte
    var stackT []byte
    lS := len(s)
    lT := len(t)
    for i:= 0; i< lS; i++ {
        if s[i] == '#' {
            if len(stackS) > 0{
                stackS = stackS[:len(stackS)-1]
            }
            
        }else {
            stackS =append(stackS, s[i])
        }
        
    }
    
    for i:= 0; i< lT; i++ {
        if t[i] == '#' {
            if len(stackT) > 0{
            stackT = stackT[:len(stackT)-1]
            }
        }else {
            stackT =append(stackT, t[i])
        }
        
    }
    
    lsS := len(stackS)
    lsT := len(stackT)
    if lsS != lsT {
        return false 
    }
    for  i := range lsS{
        if stackS[i] != stackT[i]{
            return false 
        }
    }
    return true 
}