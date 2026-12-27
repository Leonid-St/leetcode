// Last updated: 27.12.2026, 23:05:41
func maxActiveSectionsAfterTrade(s string) int {
    // [1] 0 | 1 0 0  | 1   0  0 [1] zeroBlocks = [ 1, 2, 2]
    //
    // [1] 0 0  0  1 | 0  0  1 | 0 0 [1] 
    // [1] 111011 [1]
    // [1] 0010001000100 [1]
    n := len(s)
    cnt1 := 0
    for _, n := range s {
        if n == '1' {
            cnt1++
        }
    }
    zeroBlocks := []int{}
    start, i:= 0, 0
    for i < n {
        start = i
        for i < n && s[i] == s[start]{
            i++
        }
        if s[start] == '0'{
            zeroBlocks = append(zeroBlocks, i - start)
        }
    }

    if len(zeroBlocks) < 2 {
        return cnt1
    }

    answerZero := 0

    for i:=0; i < len(zeroBlocks) - 1; i++ {
        answerZero = max(answerZero,zeroBlocks[i]+zeroBlocks[i+1])
    
    }

    return answerZero + cnt1
}