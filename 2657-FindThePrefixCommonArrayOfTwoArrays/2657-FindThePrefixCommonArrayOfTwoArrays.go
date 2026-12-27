// Last updated: 27.12.2026, 23:06:10
func findThePrefixCommonArray(A []int, B []int) []int {
    mA := make(map[int]bool,50)
    mB := make(map[int]bool,50) 
    L := len(A)
    answer := make([]int, len(A))
    for i := 0; i < L; i++ {
        a := A[i]
        b := B[i]
        plus := 0
        if a == b {
            plus++
        } else {
            if mA[b] {
                plus++
            }
            
            if mB[a] {
                plus++
            }
        }

        if i != 0 {
            answer[i] = answer[i - 1] + plus
        } else {
            answer[i] = plus
        }
        mA[a] = true
        mB[b] = true        
    }

    return answer
}